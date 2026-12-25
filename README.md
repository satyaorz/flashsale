# Flashsale

A Go reservation engine that compares three ways to sell **50 units to 500
concurrent buyers**. PostgreSQL owns stock and issues tickets. Redis serves
the stock display. An optional local AI reviewer helps choose what to test next.

**72,000 measured requests · 7,200 reservations · 64,800 sold out · 0 oversold units · 0 deadlocks** across four complete runs.

[Interactive report](evidence/compare.html) · [Raw samples and method](evidence/README.md) · [Correctness proof](docs/correctness.md) · [HTTP API](docs/api.md)

## Run it

With Go 1.26+, Make and Docker Compose, run the commands below from the
repository root. The first command needs only Go and the module dependencies.

```sh
make replay     # Recompute the published results offline
make demo       # Start PostgreSQL and Redis, run a fresh benchmark and build reports
```

Open `runs/report.html` for the new results. The raw data is in
`runs/latest.json.gz` and the tables are in `runs/report.md`. The default
experiment runs six measured rounds per strategy with a pool of 32. The
benchmark starts its own loopback HTTP listener. It does not need a running API.

To start the API as well, use `make serve`. For an installation with Docker
and no Go toolchain, use the [container quickstart](docs/api.md#docker-only).

## What happened under contention

Each row pools **12,000 buyer timings** from 24 bursts across two passes.
Every measured burst issued exactly 50 tickets to distinct buyers and returned
450 sold-out responses. All 500 client operations overlapped in every burst.

| PostgreSQL pool | Strategy | p50 ms | p95 ms | p99 ms | Version conflicts | Deadlocks | Oversold |
| ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 32 | SELECT FOR UPDATE | 963.03 | 4,421.69 | 4,692.08 | 0 | 0 | 0 |
| 32 | Optimistic version | 778.92 | 4,273.54 | 5,768.85 | 1,930 | 0 | 0 |
| 32 | Conditional UPDATE | 859.11 | 4,795.24 | 9,744.19 | 0 | 0 | 0 |
| 500 | SELECT FOR UPDATE | 944.48 | 3,495.27 | 6,219.41 | 0 | 0 | 0 |
| 500 | Optimistic version | 1,085.18 | 5,515.13 | 13,636.38 | 13,825 | 0 | 0 |
| 500 | Conditional UPDATE | 1,024.63 | 3,876.24 | 10,590.39 | 0 | 0 | 0 |

The larger pool eliminated connection waits. Optimistic version conflicts
increased more than sevenfold. Latency varied widely on the shared host,
especially in the slowest bursts. These times include HTTP, scheduling,
database waits and the Redis publish after a successful commit. Use the
[per-round breakdown](evidence/README.md#findings) before choosing a strategy.

**One additional attempt failed.** A burst had 452 timeouts. One of those
buyers later had a committed ticket. Retrying the same buyer ID returned the
original ticket without another decrement. The verifier rejected that run
from the performance tables. Its [samples and recovery record](evidence/interrupted/README.md)
are included.

[![Offline report comparing the three percentile curves and reconciled counts](evidence/preview.png)](evidence/compare.html)

## How one ticket gets issued

Every new buyer enters a PostgreSQL transaction at `READ COMMITTED`.
The sale fixes the strategy at creation time.

| API value | Stock decision |
| --- | --- |
| [`for_update`](internal/postgres/reserve.go) | Lock the row with `SELECT … FOR UPDATE`, check stock and decrement under that lock. |
| [`optimistic`](internal/postgres/optimistic.go) | Read stock and version, then update only if the version still matches. Reread after a lost comparison. |
| [`atomic`](internal/postgres/reserve.go) | Use one `UPDATE … WHERE remaining > 0 RETURNING …` to decide and decrement. |

The decrement and unique buyer receipt commit together. Each new ticket
equals the next version. A concurrent duplicate that loses the receipt
insert rolls back its decrement. Each sale preserves
`initial stock = remaining + committed tickets`. Redis cannot admit or reject a
buyer. The [proof and failure cases](docs/correctness.md) explain the assumptions.

## Repeat, audit and test

| Command | Purpose |
| --- | --- |
| `make up` | Start the two data services on loopback. |
| `make check` | Check formatting, modules, vet, race-enabled integration tests and a fresh 500-buyer round. Requires the services. |
| `make deadlock-test` | Deliberately create one deadlock on isolated test rows and check both detectors. Run separately from benchmarks. |
| `make verify-live` | Match the latest demo file with the original PostgreSQL rows. |
| `make compare` | Run 12 rounds per strategy with 32 connections and then 500. |
| `make replicate` | Run the comparison, repeat in reverse pool order and write `runs/compare.html`. |
| `make down` | Stop the project containers and keep the PostgreSQL volume. |

The larger comparison increases the local PostgreSQL connection limit to
550 and may recreate the project container. Run it on a machine with enough
memory for 500 PostgreSQL sessions. To change the standard workload, pass
`BENCH_ARGS="-buyers 100 -stock 10 -rounds 3"` to `make demo`.

### Local AI review

`make audit` uses an installed Ollama model on loopback. The default is
`qwen2.5:1.5b`. Only validated aggregate figures go to the model. It selects
an investigation and metric from an allowlist. Go computes every figure and
determines whether the run passes. See the [first review](evidence/first/review.md)
and [repeat review](evidence/repeat/review.md).

```sh
make audit RUN=evidence/first/pool-32.json.gz COMPARE=evidence/first/pool-500.json.gz
```

The project is a local benchmark and reference implementation. It trusts
caller-supplied buyer IDs and has no payment or expiration workflow. The Git
history uses the requested December 4–25, 2026 dates. The evidence retains
the actual December 28 execution timestamps.
