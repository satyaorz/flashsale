# Why a sale cannot issue more tickets than stock

A sale represents one SKU with a fixed initial supply. Every successful buyer
receives exactly one permanent reservation. There are no returns, restocks,
expiry jobs or deletes. The argument assumes all writers follow the
[reservation transaction](../internal/postgres/reserve.go) on the same
PostgreSQL primary. Administrative writes that bypass it are outside this model.

## State and invariant

For one sale let `S` be initial stock, `R` remaining stock, `V` the version and
`L` the set of committed receipts. At every committed state,

```text
0 ≤ R ≤ S
V = S − R = |L|
tickets(L) = {1, …, V}
each buyer appears in L at most once
```

The [schema](../internal/postgres/schema.sql) checks both stock bounds and
`version = stock - remaining`. The receipt table has two unique keys,
`(sale_id, buyer)` and `(sale_id, ticket)`. Agreement between two tables
additionally depends on the transaction boundary.

### Base case

Creating a fresh sale writes `(S, R, V) = (S, S, 0)` with no receipts.
Reusing the ID returns a conflict. It cannot reset an existing sale.

### Why every successful decrement starts from positive stock

All paths use `READ COMMITTED`. They first read the sale's immutable strategy
and any prior receipt for the buyer. This shared query does not decide
availability. The reservation path then uses exactly one of the following.

| Strategy | Serialization of the stock mutation |
| --- | --- |
| [FOR UPDATE](../internal/postgres/reserve.go) | A locking read waits for conflicting writers. It checks the current stock while holding the row lock, then updates that same row before releasing the lock. Even a sold-out read takes the lock. |
| [Optimistic](../internal/postgres/optimistic.go) | Read stock and version without a lock. An update requires the observed version **and** positive remaining stock. If it matches no row, count one conflict and read again in the same transaction. Each lost comparison implies at least one other committed advance. At most `S` such advances are possible. A request deadline can end the wait earlier. |
| [Atomic](../internal/postgres/reserve.go) | A single `UPDATE … WHERE id=$1 AND remaining>0 RETURNING …` changes the row. After a concurrent commit PostgreSQL checks the predicate against the new row. If that row is empty, there is no update. |

These properties follow from PostgreSQL 17's [row locking rules](https://www.postgresql.org/docs/17/explicit-locking.html#LOCKING-ROWS)
and [statement snapshots and predicate rechecks](https://www.postgresql.org/docs/17/transaction-iso.html#XACT-READ-COMMITTED).
An optimistic update can itself wait on a row lock. Its distinguishing feature
is the version test after that wait.

### Induction step

Assume the invariant holds before the next committed mutation of this row.
It starts from `R > 0`. The mutation writes `(R − 1, V + 1)` and tries to
insert ticket `V + 1` for the buyer. Both changes are in one transaction.
The only path to `COMMIT` requires exactly one inserted receipt. The ticket is
the next unused integer, and the buyer key must be unused. Therefore all four
conditions survive the commit. Transactions that roll back leave both tables
unchanged. PostgreSQL serializes competing changes to this one row, so the
argument applies to any interleaving of buyers and application instances.

It follows that `oversold = max(0, |L| − S) = 0`. The proof concerns safety.
Serving all 50 units also requires enough distinct buyers and completed
requests. The benchmark checks that separate condition for every burst.

## Retries and failure boundaries

- The idempotency key is the pair of sale ID and buyer ID. Replaying a completed
  request returns its ticket. A client that loses the result of a commit should
  retry the same key.
- Two requests can miss the initial lookup together. If both decrement in turn,
  the second receipt insert hits the buyer key and does nothing. The request
  reads the winner's ticket in a fresh statement and rolls back its own
  decrement. If the first request took the last unit, the loser also checks
  for a receipt before returning sold out.
- A ticket collision with another buyer is an error. Only the buyer key is
  handled by `ON CONFLICT`. Failed inserts, canceled lock waits and database
  errors cannot publish a speculative snapshot. An interrupted commit can
  have an unknown outcome for the client, but cannot durably apply only half
  of the transaction.
- Redis serves the stock display. After a commit, a Lua script rejects older
  versions while a newer entry exists. Entries expire after 15 seconds. If a
  publication fails, a display can be stale. A cache miss reads PostgreSQL.
  Reservations and audits bypass the cache, including when Redis says sold out.

## What the measurements establish

The [driver](../internal/experiment/driver.go) starts one goroutine per buyer
and waits for all of them at a barrier. Each has its own warmed HTTP/1.1
connection. The time from release to decoded response includes client
scheduling and connection pool waits. The server records peak simultaneous
reservation handlers and pgx counts acquisitions that waited for a connection.
A pool of 32 can queue requests even when 500 HTTP handlers are active.

The [verifier](../internal/experiment/check.go) checks every burst, including
warm-ups. For `B` unique buyers it requires `min(B, S)` new receipts and
`B − min(B, S)` sold-out responses. It checks distinct buyers, contiguous ticket
numbers, the exact buyer-to-ticket mapping, all status codes, version conflicts,
pool acquisitions and the final stock. The ledger comes from one SQL statement,
so its rows share one snapshot. `verify -live` also rereads those same ledgers
from the original database. Neither path asks a language model for a verdict.

The application counts [SQLSTATE 40P01](https://www.postgresql.org/docs/17/errcodes-appendix.html)
on the reservation path and does not retry it. Lost version comparisons are
counted separately. The driver also compares `pg_stat_database.deadlocks`
before and after each burst and across bursts. These [cumulative statistics](https://www.postgresql.org/docs/17/monitoring-stats.html#MONITORING-STATS-VIEWS)
can lag and include other sessions. Use a dedicated database. A nonzero
starting counter is fine. `make deadlock-test` deliberately takes two rows
in opposite order outside the benchmark and checks for exactly one victim.

A successful run demonstrates the tested interleavings on this host. It gives
no guarantee of a particular tail latency, fairness between buyers, or freedom
from deadlocks in a future multi-SKU checkout.

## Independent SQL check

On the original database, this query should return no rows for the benchmark
sales. It checks the committed state without using the Go verifier. The
per-request HTTP results are available separately in the raw evidence.

```sql
SELECT s.id, s.stock, s.remaining, s.version, count(r.ticket) AS issued
FROM flashsale.sales s
LEFT JOIN flashsale.receipts r ON r.sale_id = s.id
WHERE s.id LIKE 'bench-%'
GROUP BY s.id
HAVING count(r.ticket) > s.stock
    OR count(r.ticket) + s.remaining <> s.stock
    OR count(r.ticket) <> s.version
    OR count(DISTINCT r.buyer) <> count(r.ticket)
    OR count(DISTINCT r.ticket) <> count(r.ticket)
    OR coalesce(min(r.ticket), 1) <> 1
    OR coalesce(max(r.ticket), 0) <> count(r.ticket);
```
