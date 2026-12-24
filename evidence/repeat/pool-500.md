# Flash sale benchmark

**500 concurrent buyers · 50 units · 500 PostgreSQL connections**

Run `bench-FQQLC75RRLVKWNJUYICG2XZSCW` started at 2026-12-28T14:42:17Z. The 36 measured bursts contain 18000 requests.
Each strategy used a fresh sale per burst, with 12 measured and 1 excluded for warm-up.

## Buyer outcomes and response time

All times are milliseconds. Percentiles pool individual requests across measured bursts of the same strategy.

| Strategy | Reserved | Sold out | Oversold | p50 | p95 | p99 | Max | Version conflicts | Deadlocks |
|:--|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| `for_update` | 600 | 5400 | 0 | 977.996 | 1338.863 | 1383.152 | 1400.986 | 0 | 0 |
| `optimistic` | 600 | 5400 | 0 | 1121.007 | 1979.122 | 2184.392 | 2233.643 | 7134 | 0 |
| `atomic` | 600 | 5400 | 0 | 1100.248 | 3683.932 | 3841.939 | 3885.588 | 0 | 0 |

## Successful and rejected requests

A dash means the group has no samples. All times are milliseconds.

| Strategy | Reserved p95 | Reserved p99 | Sold out p95 | Sold out p99 | Range of burst p99s |
|:--|--:|--:|--:|--:|--:|
| `for_update` | 966.097 | 1107.333 | 1343.990 | 1384.498 | 762.073–1398.182 |
| `optimistic` | 1250.072 | 1716.154 | 2005.698 | 2188.966 | 954.740–2229.459 |
| `atomic` | 2898.491 | 3492.339 | 3704.576 | 3845.900 | 719.392–3883.019 |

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
| 1 | `for_update` | 500 | 50 | 450 | 0 | 1000.443 | 1012.657 | 0 | 0 |
| 1 | `optimistic` | 500 | 50 | 450 | 0 | 1234.194 | 1252.138 | 499 | 0 |
| 1 | `atomic` | 500 | 50 | 450 | 0 | 1007.098 | 1021.819 | 0 | 0 |
| 2 | `optimistic` | 500 | 50 | 450 | 0 | 1238.124 | 1256.031 | 499 | 0 |
| 2 | `atomic` | 500 | 50 | 450 | 0 | 1037.454 | 1048.475 | 0 | 0 |
| 2 | `for_update` | 500 | 50 | 450 | 0 | 1211.061 | 1222.655 | 0 | 0 |
| 3 | `atomic` | 500 | 50 | 450 | 0 | 1138.193 | 1149.765 | 0 | 0 |
| 3 | `for_update` | 500 | 50 | 450 | 0 | 1386.843 | 1398.182 | 0 | 0 |
| 3 | `optimistic` | 500 | 50 | 450 | 0 | 2212.293 | 2229.459 | 499 | 0 |
| 4 | `atomic` | 500 | 50 | 450 | 0 | 1407.124 | 1416.948 | 0 | 0 |
| 4 | `optimistic` | 500 | 50 | 450 | 0 | 1225.841 | 1239.424 | 566 | 0 |
| 4 | `for_update` | 500 | 50 | 450 | 0 | 1147.248 | 1158.645 | 0 | 0 |
| 5 | `optimistic` | 500 | 50 | 450 | 0 | 1254.736 | 1271.632 | 758 | 0 |
| 5 | `for_update` | 500 | 50 | 450 | 0 | 1077.417 | 1090.714 | 0 | 0 |
| 5 | `atomic` | 500 | 50 | 450 | 0 | 2688.291 | 2698.610 | 0 | 0 |
| 6 | `for_update` | 500 | 50 | 450 | 0 | 1308.715 | 1319.718 | 0 | 0 |
| 6 | `atomic` | 500 | 50 | 450 | 0 | 1066.397 | 1076.290 | 0 | 0 |
| 6 | `optimistic` | 500 | 50 | 450 | 0 | 1462.576 | 1476.429 | 653 | 0 |
| 7 | `for_update` | 500 | 50 | 450 | 0 | 1038.511 | 1047.667 | 0 | 0 |
| 7 | `optimistic` | 500 | 50 | 450 | 0 | 1235.181 | 1246.704 | 718 | 0 |
| 7 | `atomic` | 500 | 50 | 450 | 0 | 1356.549 | 1368.438 | 0 | 0 |
| 8 | `optimistic` | 500 | 50 | 450 | 0 | 1475.304 | 1488.217 | 499 | 0 |
| 8 | `atomic` | 500 | 50 | 450 | 0 | 1291.864 | 1302.776 | 0 | 0 |
| 8 | `for_update` | 500 | 50 | 450 | 0 | 1384.421 | 1394.109 | 0 | 0 |
| 9 | `atomic` | 500 | 50 | 450 | 0 | 1357.815 | 1370.817 | 0 | 0 |
| 9 | `for_update` | 500 | 50 | 450 | 0 | 1362.732 | 1372.767 | 0 | 0 |
| 9 | `optimistic` | 500 | 50 | 450 | 0 | 1406.227 | 1421.393 | 522 | 0 |
| 10 | `atomic` | 500 | 50 | 450 | 0 | 1214.135 | 1226.151 | 0 | 0 |
| 10 | `optimistic` | 500 | 50 | 450 | 0 | 1654.411 | 1669.875 | 499 | 0 |
| 10 | `for_update` | 500 | 50 | 450 | 0 | 873.469 | 883.988 | 0 | 0 |
| 11 | `optimistic` | 500 | 50 | 450 | 0 | 939.464 | 954.740 | 683 | 0 |
| 11 | `for_update` | 500 | 50 | 450 | 0 | 773.449 | 784.338 | 0 | 0 |
| 11 | `atomic` | 500 | 50 | 450 | 0 | 706.487 | 719.392 | 0 | 0 |
| 12 | `for_update` | 500 | 50 | 450 | 0 | 751.415 | 762.073 | 0 | 0 |
| 12 | `atomic` | 500 | 50 | 450 | 0 | 3865.575 | 3883.019 | 0 | 0 |
| 12 | `optimistic` | 500 | 50 | 450 | 0 | 943.801 | 960.766 | 739 | 0 |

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
