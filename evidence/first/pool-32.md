# Flash sale benchmark

**500 concurrent buyers · 50 units · 32 PostgreSQL connections**

Run `bench-MSU73FSIWPOLXI4VKSF2S5D5DL` started at 2026-12-28T14:36:03Z. The 36 measured bursts contain 18000 requests.
Each strategy used a fresh sale per burst, with 12 measured and 1 excluded for warm-up.

## Buyer outcomes and response time

All times are milliseconds. Percentiles pool individual requests across measured bursts of the same strategy.

| Strategy | Reserved | Sold out | Oversold | p50 | p95 | p99 | Max | Version conflicts | Deadlocks |
|:--|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| `for_update` | 600 | 5400 | 0 | 960.837 | 4282.955 | 4564.253 | 4619.518 | 0 | 0 |
| `optimistic` | 600 | 5400 | 0 | 770.706 | 4232.927 | 4288.044 | 4298.633 | 970 | 0 |
| `atomic` | 600 | 5400 | 0 | 886.180 | 4770.618 | 4805.013 | 4813.455 | 0 | 0 |

## Successful and rejected requests

A dash means the group has no samples. All times are milliseconds.

| Strategy | Reserved p95 | Reserved p99 | Sold out p95 | Sold out p99 | Range of burst p99s |
|:--|--:|--:|--:|--:|--:|
| `for_update` | 1698.233 | 4066.325 | 4308.759 | 4570.114 | 981.679–4613.886 |
| `optimistic` | 1904.137 | 3698.837 | 4241.603 | 4289.121 | 505.837–4297.992 |
| `atomic` | 3028.470 | 4182.392 | 4774.400 | 4806.300 | 420.142–4811.200 |

## Pool pressure

The range shows minimum and maximum peak active HTTP handlers across bursts. Pool wait is measured by pgx.
Mean wait divides total waiting time by **all** requests, including immediate acquisitions.

| Strategy | Peak handlers | Acquisitions that waited | Share | Mean wait (ms) |
|:--|--:|--:|--:|--:|
| `for_update` | 500–500 | 5616 | 93.6% | 1156.505 |
| `optimistic` | 499–500 | 5616 | 93.6% | 1064.387 |
| `atomic` | 500–500 | 5616 | 93.6% | 1377.639 |

## Measured bursts in execution order

| Round | Strategy | Peak handlers | Reserved | Sold out | Oversold | p95 (ms) | p99 (ms) | Version conflicts | Deadlocks |
|--:|:--|--:|--:|--:|--:|--:|--:|--:|--:|
| 1 | `for_update` | 500 | 50 | 450 | 0 | 2249.998 | 2264.741 | 0 | 0 |
| 1 | `optimistic` | 499 | 50 | 450 | 0 | 755.949 | 759.165 | 82 | 0 |
| 1 | `atomic` | 500 | 50 | 450 | 0 | 3833.119 | 3837.116 | 0 | 0 |
| 2 | `optimistic` | 500 | 50 | 450 | 0 | 4295.958 | 4297.992 | 80 | 0 |
| 2 | `atomic` | 500 | 50 | 450 | 0 | 1433.528 | 1436.379 | 0 | 0 |
| 2 | `for_update` | 500 | 50 | 450 | 0 | 1068.982 | 1088.144 | 0 | 0 |
| 3 | `atomic` | 500 | 50 | 450 | 0 | 733.623 | 735.112 | 0 | 0 |
| 3 | `for_update` | 500 | 50 | 450 | 0 | 1012.387 | 1036.849 | 0 | 0 |
| 3 | `optimistic` | 499 | 50 | 450 | 0 | 810.585 | 813.943 | 80 | 0 |
| 4 | `atomic` | 500 | 50 | 450 | 0 | 752.280 | 754.288 | 0 | 0 |
| 4 | `optimistic` | 500 | 50 | 450 | 0 | 825.883 | 827.628 | 81 | 0 |
| 4 | `for_update` | 500 | 50 | 450 | 0 | 1231.282 | 1248.026 | 0 | 0 |
| 5 | `optimistic` | 500 | 50 | 450 | 0 | 1252.820 | 1255.853 | 83 | 0 |
| 5 | `for_update` | 500 | 50 | 450 | 0 | 1131.518 | 1143.627 | 0 | 0 |
| 5 | `atomic` | 500 | 50 | 450 | 0 | 923.104 | 924.448 | 0 | 0 |
| 6 | `for_update` | 500 | 50 | 450 | 0 | 1150.430 | 1161.445 | 0 | 0 |
| 6 | `atomic` | 500 | 50 | 450 | 0 | 774.330 | 776.670 | 0 | 0 |
| 6 | `optimistic` | 500 | 50 | 450 | 0 | 746.539 | 747.776 | 84 | 0 |
| 7 | `for_update` | 500 | 50 | 450 | 0 | 964.125 | 981.679 | 0 | 0 |
| 7 | `optimistic` | 500 | 50 | 450 | 0 | 779.178 | 781.359 | 80 | 0 |
| 7 | `atomic` | 500 | 50 | 450 | 0 | 923.889 | 925.533 | 0 | 0 |
| 8 | `optimistic` | 500 | 50 | 450 | 0 | 752.165 | 755.148 | 80 | 0 |
| 8 | `atomic` | 500 | 50 | 450 | 0 | 808.144 | 809.688 | 0 | 0 |
| 8 | `for_update` | 500 | 50 | 450 | 0 | 1034.133 | 1044.788 | 0 | 0 |
| 9 | `atomic` | 500 | 50 | 450 | 0 | 2678.955 | 2679.894 | 0 | 0 |
| 9 | `for_update` | 500 | 50 | 450 | 0 | 1132.853 | 1144.851 | 0 | 0 |
| 9 | `optimistic` | 500 | 50 | 450 | 0 | 914.748 | 916.253 | 80 | 0 |
| 10 | `atomic` | 500 | 50 | 450 | 0 | 1071.865 | 1073.967 | 0 | 0 |
| 10 | `optimistic` | 500 | 50 | 450 | 0 | 825.158 | 828.197 | 80 | 0 |
| 10 | `for_update` | 500 | 50 | 450 | 0 | 989.195 | 998.162 | 0 | 0 |
| 11 | `optimistic` | 500 | 50 | 450 | 0 | 2598.645 | 2601.088 | 80 | 0 |
| 11 | `for_update` | 500 | 50 | 450 | 0 | 1394.539 | 1407.577 | 0 | 0 |
| 11 | `atomic` | 500 | 50 | 450 | 0 | 4809.920 | 4811.200 | 0 | 0 |
| 12 | `for_update` | 500 | 50 | 450 | 0 | 4593.505 | 4613.886 | 0 | 0 |
| 12 | `atomic` | 500 | 50 | 450 | 0 | 418.586 | 420.142 | 0 | 0 |
| 12 | `optimistic` | 500 | 50 | 450 | 0 | 504.117 | 505.837 | 80 | 0 |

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
