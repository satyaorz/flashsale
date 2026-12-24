# Flash sale benchmark

**500 concurrent buyers · 50 units · 32 PostgreSQL connections**

Run `bench-3LYWFEX23EQA2UJPVZ3NS4WLTU` started at 2026-12-28T14:43:19Z. The 36 measured bursts contain 18000 requests.
Each strategy used a fresh sale per burst, with 12 measured and 1 excluded for warm-up.

## Buyer outcomes and response time

All times are milliseconds. Percentiles pool individual requests across measured bursts of the same strategy.

| Strategy | Reserved | Sold out | Oversold | p50 | p95 | p99 | Max | Version conflicts | Deadlocks |
|:--|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| `for_update` | 600 | 5400 | 0 | 967.518 | 4585.851 | 4728.212 | 4773.459 | 0 | 0 |
| `optimistic` | 600 | 5400 | 0 | 820.168 | 5736.278 | 5777.980 | 5786.751 | 960 | 0 |
| `atomic` | 600 | 5400 | 0 | 842.865 | 9724.894 | 9750.361 | 9756.256 | 0 | 0 |

## Successful and rejected requests

A dash means the group has no samples. All times are milliseconds.

| Strategy | Reserved p95 | Reserved p99 | Sold out p95 | Sold out p99 | Range of burst p99s |
|:--|--:|--:|--:|--:|--:|
| `for_update` | 2385.976 | 4338.221 | 4601.109 | 4734.661 | 578.186–4770.288 |
| `optimistic` | 3563.101 | 5207.650 | 5740.669 | 5779.861 | 339.080–5786.560 |
| `atomic` | 2126.827 | 9052.879 | 9728.846 | 9750.765 | 271.354–9755.775 |

## Pool pressure

The range shows minimum and maximum peak active HTTP handlers across bursts. Pool wait is measured by pgx.
Mean wait divides total waiting time by **all** requests, including immediate acquisitions.

| Strategy | Peak handlers | Acquisitions that waited | Share | Mean wait (ms) |
|:--|--:|--:|--:|--:|
| `for_update` | 500–500 | 5616 | 93.6% | 1106.369 |
| `optimistic` | 500–500 | 5616 | 93.6% | 1576.268 |
| `atomic` | 500–500 | 5616 | 93.6% | 1587.691 |

## Measured bursts in execution order

| Round | Strategy | Peak handlers | Reserved | Sold out | Oversold | p95 (ms) | p99 (ms) | Version conflicts | Deadlocks |
|--:|:--|--:|--:|--:|--:|--:|--:|--:|--:|
| 1 | `for_update` | 500 | 50 | 450 | 0 | 592.219 | 601.016 | 0 | 0 |
| 1 | `optimistic` | 500 | 50 | 450 | 0 | 481.346 | 482.641 | 80 | 0 |
| 1 | `atomic` | 500 | 50 | 450 | 0 | 459.569 | 461.415 | 0 | 0 |
| 2 | `optimistic` | 500 | 50 | 450 | 0 | 832.833 | 834.141 | 80 | 0 |
| 2 | `atomic` | 500 | 50 | 450 | 0 | 640.852 | 641.789 | 0 | 0 |
| 2 | `for_update` | 500 | 50 | 450 | 0 | 791.460 | 803.257 | 0 | 0 |
| 3 | `atomic` | 500 | 50 | 450 | 0 | 882.492 | 883.732 | 0 | 0 |
| 3 | `for_update` | 500 | 50 | 450 | 0 | 828.549 | 841.466 | 0 | 0 |
| 3 | `optimistic` | 500 | 50 | 450 | 0 | 701.388 | 703.451 | 80 | 0 |
| 4 | `atomic` | 500 | 50 | 450 | 0 | 659.601 | 660.547 | 0 | 0 |
| 4 | `optimistic` | 500 | 50 | 450 | 0 | 677.813 | 679.019 | 80 | 0 |
| 4 | `for_update` | 500 | 50 | 450 | 0 | 1398.512 | 1409.879 | 0 | 0 |
| 5 | `optimistic` | 500 | 50 | 450 | 0 | 685.680 | 686.990 | 80 | 0 |
| 5 | `for_update` | 500 | 50 | 450 | 0 | 854.211 | 864.566 | 0 | 0 |
| 5 | `atomic` | 500 | 50 | 450 | 0 | 883.302 | 884.809 | 0 | 0 |
| 6 | `for_update` | 500 | 50 | 450 | 0 | 1115.239 | 1130.254 | 0 | 0 |
| 6 | `atomic` | 500 | 50 | 450 | 0 | 3131.850 | 3133.802 | 0 | 0 |
| 6 | `optimistic` | 500 | 50 | 450 | 0 | 5784.640 | 5786.560 | 80 | 0 |
| 7 | `for_update` | 500 | 50 | 450 | 0 | 4758.388 | 4770.288 | 0 | 0 |
| 7 | `optimistic` | 500 | 50 | 450 | 0 | 1263.102 | 1265.268 | 80 | 0 |
| 7 | `atomic` | 500 | 50 | 450 | 0 | 9754.541 | 9755.775 | 0 | 0 |
| 8 | `optimistic` | 500 | 50 | 450 | 0 | 3780.529 | 3781.780 | 80 | 0 |
| 8 | `atomic` | 500 | 50 | 450 | 0 | 1055.197 | 1056.377 | 0 | 0 |
| 8 | `for_update` | 500 | 50 | 450 | 0 | 1276.321 | 1287.158 | 0 | 0 |
| 9 | `atomic` | 500 | 50 | 450 | 0 | 1211.912 | 1213.039 | 0 | 0 |
| 9 | `for_update` | 500 | 50 | 450 | 0 | 1147.488 | 1155.288 | 0 | 0 |
| 9 | `optimistic` | 500 | 50 | 450 | 0 | 2011.691 | 2013.216 | 80 | 0 |
| 10 | `atomic` | 500 | 50 | 450 | 0 | 3093.712 | 3095.805 | 0 | 0 |
| 10 | `optimistic` | 500 | 50 | 450 | 0 | 3760.744 | 3762.825 | 80 | 0 |
| 10 | `for_update` | 500 | 50 | 450 | 0 | 1641.497 | 1659.000 | 0 | 0 |
| 11 | `optimistic` | 500 | 50 | 450 | 0 | 1466.105 | 1469.993 | 80 | 0 |
| 11 | `for_update` | 500 | 50 | 450 | 0 | 1665.960 | 1679.641 | 0 | 0 |
| 11 | `atomic` | 500 | 50 | 450 | 0 | 273.041 | 275.186 | 0 | 0 |
| 12 | `for_update` | 500 | 50 | 450 | 0 | 564.291 | 578.186 | 0 | 0 |
| 12 | `atomic` | 500 | 50 | 450 | 0 | 269.761 | 271.354 | 0 | 0 |
| 12 | `optimistic` | 500 | 50 | 450 | 0 | 336.021 | 339.080 | 80 | 0 |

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
