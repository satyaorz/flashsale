# Reproducing the measurements

[Open the interactive report](compare.html) locally. It is self-contained and
has no network dependencies. Switch pool size, select a pass and round, or
isolate buyers who received a ticket. The accounting table always covers the
whole selected burst, even when the chart filters by outcome.

## What was recorded

The author and committer dates follow the requested December 4–25 history.
The experiments actually ran on **December 28, 2026**. Their UTC start times
are in the raw files and reports. The measured binary was built with Go
1.27.2 from clean commit `8a63df2455b123a6be40696aed52e4b7e7a204e2`.
Subsequent changes added receipt lookup, failure diagnostics and report tooling.
The reservation code is unchanged.

The host was a shared Linux host with a 12th Gen Intel Core i5-12450H and
12 logical CPUs. PostgreSQL 17.11 and Redis 7.4.11 ran in Docker, with the Go
driver and API in one process on the host. PostgreSQL used a persistent
volume, `max_connections=550`, `fsync=on` and `synchronous_commit=on` in all
four completed runs. There was no CPU or disk isolation.

| Pass | Pool | Raw samples | Per-round results | Local model review |
| --- | ---: | --- | --- | --- |
| 1 | 32 | [JSON.gz](first/pool-32.json.gz) | [Markdown](first/pool-32.md) | [Review](first/review.md) |
| 1 | 500 | [JSON.gz](first/pool-500.json.gz) | [Markdown](first/pool-500.md) | [Review](first/review.md) |
| 2 | 500 | [JSON.gz](repeat/pool-500.json.gz) | [Markdown](repeat/pool-500.md) | [Review](repeat/review.md) |
| 2 | 32 | [JSON.gz](repeat/pool-32.json.gz) | [Markdown](repeat/pool-32.md) | [Review](repeat/review.md) |

The first attempt at pool 500 was **rejected** after a timeout. Its
[raw evidence and late receipt](interrupted/README.md) are preserved
separately. The replacement run used the same workload, binary and deadlines.
The second pass reversed pool order to test whether the observations repeated.
This is a comparison of completed runs. It cannot estimate a deployment's
timeout probability.

## Design

- A round runs all three strategies in sequence. Six consecutive measured
  rounds cover all six permutations. Each pass used two such blocks per
  pool size. A fresh sale had 50 units, and 500 distinct buyers each requested one.
- For every run, one warm-up per strategy was checked and excluded from timing
  summaries. The four completed runs include 12 warm-up bursts and 144 measured
  bursts. All 156 PostgreSQL ledgers still matched the saved receipts after
  the PostgreSQL container was recreated against its persistent volume.
- Each strategy and pool combination contributes 24 measured bursts and
  12,000 observations. Sorting those individual observations puts p95 at
  rank 11,400 and p99 at 11,880. Timings include client scheduling, loopback
  HTTP, database pool and row waits, SQL execution and response handling.
  A new reservation also publishes a Redis snapshot after commit.
- In each of the 144 measured bursts, the latest client dispatch preceded the
  earliest completed response. Even the shortest common interval was 2.18 ms.
  All 500 client operations therefore overlapped. On the server, 142 bursts
  peaked at 500 active handlers and two at 499. The latter both used the
  smaller pool. Every attempt acquired a database connection. Waiting for a
  free connection counts toward response time.
- The primary deadlock measure counts reservation errors with SQLSTATE
  `40P01`. The database-wide counter was 1 before and after every burst.
  That existing event was the [positive control](../internal/httpapi/deadlock_test.go).
  All analyzed runs had zero additional events.

## Findings

**Connection waits and retries.** At pool 32, 468 of 500 requests per burst waited for a
connection. At pool 500, none did. Optimistic locking lost 1,930 version
comparisons with 32 connections and 13,825 with 500. The repeat showed the
same direction as the first pass. A single buyer can lose more than one
comparison before receiving an outcome.

**The slowest bursts matter.** The table compares the median of the 24
individual burst p99s with p99 computed across all 12,000 requests. For
the median of an even number of bursts, the two central values are averaged.
Both columns use milliseconds.

| Pool | Strategy | Median burst p99 | Pooled request p99 |
| ---: | --- | ---: | ---: |
| 32 | `for_update` | 1,144.239 | 4,692.083 |
| 32 | `optimistic` | 827.913 | 5,768.851 |
| 32 | `atomic` | 904.629 | 9,744.187 |
| 500 | `for_update` | 1,127.272 | 6,219.410 |
| 500 | `optimistic` | 1,301.563 | 13,636.377 |
| 500 | `atomic` | 1,194.825 | 10,590.386 |

For example, optimistic locking at pool 500 had a request p99 of 13,719.633 ms
in pass 1 and 2,184.392 ms in pass 2. The same code and load produced very
different tails. On this host `for_update` had the smallest pooled p99 at both
pool sizes. The measurements are too variable to claim a universal winner.

**AI review is advisory.** On each pass the local model selected connection
pool pressure for further investigation and winner p99 as the metric to track.
A useful next experiment would test intermediate pool sizes on a dedicated
host, using the same two-pass design and monitoring storage stalls. The
[reservation proof](../docs/correctness.md) and the verified measurements
stand independently of these suggestions.

## Check the evidence

From the repository root, run `make replay`. It needs Go and the module
dependencies. It reads all samples, recomputes the aggregate statistics and
regenerates the four Markdown reports and combined HTML in memory. It checks
the generated files byte for byte. A separate test requires the interrupted
run to fail verification and checks its later replay. No services or model
are required.

The following commands inspect one burst and rebuild the dashboard from the saved files.

```sh
gzip -dc evidence/first/pool-32.json.gz | jq '.trials[3] | {round, strategy, server, database, ledger}'
make build
bin/flashsale dashboard -out runs/rebuilt.html \
  evidence/first/pool-32.json.gz evidence/first/pool-500.json.gz \
  evidence/repeat/pool-32.json.gz evidence/repeat/pool-500.json.gz
cmp evidence/compare.html runs/rebuilt.html
```

For a new set of four runs, use `make replicate`. Results go under `runs/`.
The command increases the local PostgreSQL connection limit and can recreate
the project container. It preserves the database volume. On the original
database, `make verify-live RUN=runs/pool-32.json.gz` also compares the
recorded rows with their current committed state.
