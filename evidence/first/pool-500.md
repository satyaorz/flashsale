# Flash sale benchmark

**500 concurrent buyers · 50 units · 500 PostgreSQL connections**

Run `bench-NBZEYSRAIDGCDOMEXUN35WOFAG` started at 2026-12-28T14:39:38Z. The 36 measured bursts contain 18000 requests.
Each strategy used a fresh sale per burst, with 12 measured and 1 excluded for warm-up.

## Buyer outcomes and response time

All times are milliseconds. Percentiles pool individual requests across measured bursts of the same strategy.

| Strategy | Reserved | Sold out | Oversold | p50 | p95 | p99 | Max | Version conflicts | Deadlocks |
|:--|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| `for_update` | 600 | 5400 | 0 | 843.977 | 6116.899 | 6255.698 | 6287.541 | 0 | 0 |
| `optimistic` | 600 | 5400 | 0 | 976.722 | 13468.462 | 13719.633 | 13781.991 | 6691 | 0 |
| `atomic` | 600 | 5400 | 0 | 786.642 | 10428.684 | 10640.851 | 10704.482 | 0 | 0 |

## Successful and rejected requests

A dash means the group has no samples. All times are milliseconds.

| Strategy | Reserved p95 | Reserved p99 | Sold out p95 | Sold out p99 | Range of burst p99s |
|:--|--:|--:|--:|--:|--:|
| `for_update` | 2123.576 | 5896.423 | 6136.457 | 6258.767 | 458.109–6284.758 |
| `optimistic` | 5979.047 | 13281.140 | 13497.276 | 13725.371 | 595.807–13778.573 |
| `atomic` | 3075.174 | 10034.788 | 10455.716 | 10645.230 | 453.533–10698.991 |

## Pool pressure

The range shows minimum and maximum peak active HTTP handlers across bursts. Pool wait is measured by pgx.
Mean wait divides total waiting time by **all** requests, including immediate acquisitions.

| Strategy | Peak handlers | Acquisitions that waited | Share | Mean wait (ms) |
|:--|--:|--:|--:|--:|
| `for_update` | 500–500 | 0 | 0.0% | 0.000 |
| `optimistic` | 500–500 | 0 | 0.0% | 0.000 |
| `atomic` | 500–500 | 0 | 0.0% | 0.000 |

## Measured bursts in execution order

| Round | Strategy | Peak handlers | Reserved | Sold out | Oversold | p95 (ms) | p99 (ms) | Version conflicts | Deadlocks |
|--:|:--|--:|--:|--:|--:|--:|--:|--:|--:|
| 1 | `for_update` | 500 | 50 | 450 | 0 | 1266.071 | 1282.510 | 0 | 0 |
| 1 | `optimistic` | 500 | 50 | 450 | 0 | 1356.747 | 1386.481 | 499 | 0 |
| 1 | `atomic` | 500 | 50 | 450 | 0 | 1136.879 | 1163.499 | 0 | 0 |
| 2 | `optimistic` | 500 | 50 | 450 | 0 | 1042.792 | 1061.656 | 573 | 0 |
| 2 | `atomic` | 500 | 50 | 450 | 0 | 1954.358 | 1976.524 | 0 | 0 |
| 2 | `for_update` | 500 | 50 | 450 | 0 | 6274.086 | 6284.758 | 0 | 0 |
| 3 | `atomic` | 500 | 50 | 450 | 0 | 3978.709 | 4000.382 | 0 | 0 |
| 3 | `for_update` | 500 | 50 | 450 | 0 | 3571.146 | 3581.350 | 0 | 0 |
| 3 | `optimistic` | 500 | 50 | 450 | 0 | 3499.958 | 3522.236 | 499 | 0 |
| 4 | `atomic` | 500 | 50 | 450 | 0 | 10680.560 | 10698.991 | 0 | 0 |
| 4 | `optimistic` | 500 | 50 | 450 | 0 | 1311.775 | 1331.494 | 612 | 0 |
| 4 | `for_update` | 500 | 50 | 450 | 0 | 2684.211 | 2695.315 | 0 | 0 |
| 5 | `optimistic` | 500 | 50 | 450 | 0 | 1464.334 | 1484.172 | 646 | 0 |
| 5 | `for_update` | 500 | 50 | 450 | 0 | 1084.322 | 1095.899 | 0 | 0 |
| 5 | `atomic` | 500 | 50 | 450 | 0 | 909.698 | 926.423 | 0 | 0 |
| 6 | `for_update` | 500 | 50 | 450 | 0 | 1153.822 | 1163.167 | 0 | 0 |
| 6 | `atomic` | 500 | 50 | 450 | 0 | 2102.668 | 2114.242 | 0 | 0 |
| 6 | `optimistic` | 500 | 50 | 450 | 0 | 2323.545 | 2341.369 | 499 | 0 |
| 7 | `for_update` | 500 | 50 | 450 | 0 | 1534.510 | 1546.835 | 0 | 0 |
| 7 | `optimistic` | 500 | 50 | 450 | 0 | 5613.735 | 5632.067 | 499 | 0 |
| 7 | `atomic` | 500 | 50 | 450 | 0 | 1745.929 | 1756.588 | 0 | 0 |
| 8 | `optimistic` | 500 | 50 | 450 | 0 | 13759.420 | 13778.573 | 641 | 0 |
| 8 | `atomic` | 500 | 50 | 450 | 0 | 616.792 | 631.683 | 0 | 0 |
| 8 | `for_update` | 500 | 50 | 450 | 0 | 494.915 | 506.658 | 0 | 0 |
| 9 | `atomic` | 500 | 50 | 450 | 0 | 823.583 | 835.239 | 0 | 0 |
| 9 | `for_update` | 500 | 50 | 450 | 0 | 448.243 | 458.109 | 0 | 0 |
| 9 | `optimistic` | 500 | 50 | 450 | 0 | 594.315 | 607.482 | 500 | 0 |
| 10 | `atomic` | 500 | 50 | 450 | 0 | 443.303 | 454.074 | 0 | 0 |
| 10 | `optimistic` | 500 | 50 | 450 | 0 | 586.134 | 603.425 | 531 | 0 |
| 10 | `for_update` | 500 | 50 | 450 | 0 | 500.975 | 509.480 | 0 | 0 |
| 11 | `optimistic` | 500 | 50 | 450 | 0 | 678.968 | 698.619 | 596 | 0 |
| 11 | `for_update` | 500 | 50 | 450 | 0 | 534.160 | 544.921 | 0 | 0 |
| 11 | `atomic` | 500 | 50 | 450 | 0 | 450.176 | 462.269 | 0 | 0 |
| 12 | `for_update` | 500 | 50 | 450 | 0 | 463.677 | 473.309 | 0 | 0 |
| 12 | `atomic` | 500 | 50 | 450 | 0 | 441.452 | 453.533 | 0 | 0 |
| 12 | `optimistic` | 500 | 50 | 450 | 0 | 581.587 | 595.807 | 596 | 0 |

## How to interpret the measurements

- The driver opens one HTTP/1.1 connection per buyer on loopback. Time starts at a common release barrier and ends after decoding the response. It includes client scheduling, pool waits, PostgreSQL, and post-commit Redis publication on successful reservations.
- Each percentile uses the observation at one-based rank `ceil(p × n / 100)` in the sorted sample. A version conflict counts one lost compare-and-swap. Several can belong to one buyer.
- The server counts PostgreSQL SQLSTATE `40P01` directly. The database-wide deadlock counter also stayed unchanged during every burst. That second counter can lag or include unrelated sessions.
- The offline check matched every buyer and ticket to the PostgreSQL ledger, checked stock conservation, and reconciled client outcomes with server counts. It required zero failed requests, replays, cache errors and deadlocks, including during warm-ups.
- These observations cover this workload and host. Concurrent activity, CPU scheduling, persistence settings and pool size affect the results.

## Runtime

| Component | Value |
|:--|:--|
| Go | go1.27.2 on linux/amd64 |
| Logical CPUs / GOMAXPROCS | 12 / 12 |
| PostgreSQL | 17.11 · READ COMMITTED · max_connections 550 |
| Durability | synchronous_commit on · fsync on |
| Redis | 7.4.11 |
