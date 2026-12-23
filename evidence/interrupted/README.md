# An interrupted burst and a late receipt

The first 12-round experiment with 500 connections stopped on the 33rd burst, during round
10 of `for_update`. All 500 buyers started, 48 received HTTP 201 and 452
received HTTP 504 after the request deadline. The database deadlock counter
remained at 1, its starting value after the separate detector test. The
benchmark process observed no SQLSTATE 40P01.

**This run failed.** It is excluded from the latency comparison. The raw
[interrupted run](interrupted.json.gz) is preserved so the failure can be
inspected alongside the two complete runs.

| Observation | Tickets | Stock left | Oversold |
| --- | ---: | ---: | ---: |
| Immediate end-of-burst ledger | 48 | 2 | 0 |
| Later PostgreSQL read | 49 | 1 | 0 |
| After retrying buyer `b0221` | 49 | 1 | 0 |

The later read contained all 48 previous tickets plus ticket 49 for `b0221`.
That buyer had received a 504. A repeat PUT for the same sale and buyer
returned HTTP 200 with `{"outcome":"replayed","ticket":49,"version_conflicts":0}`.
The [recovery record](recovery.json) contains the second ledger, the replay
response and the audits before and after the retry. The observations are
consistent with a commit that became visible after the original deadline.
They do not establish the cause of the stall.

A timeout leaves the commit outcome uncertain. Read the buyer's receipt
from PostgreSQL to learn what is currently visible. If the buyer still wants
the reservation, retry the PUT with the **same** buyer ID. A missing receipt
can mean an earlier transaction is still in flight. Changing the ID would
create a new request and could consume another unit.

The server uses a 15-second request deadline. The retry of the full benchmark
kept the same deadline, durability settings and workload. The report includes
only runs whose buyers and database ledgers completely reconcile. The rejected
attempt is retained here to make that selection explicit.
