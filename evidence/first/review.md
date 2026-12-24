# Local AI audit

Ollama model `qwen2.5:1.5b` selected **Connection pool pressure** on 2026-12-28T14:45:50Z. Its recommended measure for the next trial is **p99 for buyers who obtained a ticket**.

**Suggested control**

Hold the workload fixed and vary only the pool size. Track mean pool wait alongside winner and overall p99.

## Verified measurements

- `bench-MSU73FSIWPOLXI4VKSF2S5D5DL` used a pool of 32. Measured rounds per strategy totaled 12, with 500 buyers for 50 units per burst.
- `bench-NBZEYSRAIDGCDOMEXUN35WOFAG` used a pool of 500. Measured rounds per strategy totaled 12, with 500 buyers for 50 units per burst.

| Pool | Strategy | p95 ms | p99 ms | Winner p99 ms | Burst p99 range (ms) | Version conflicts | Waited for pool | Mean wait ms |
|--:|:--|--:|--:|--:|--:|--:|--:|--:|
| 32 | `for_update` | 4282.96 | 4564.25 | 4066.33 | 981.68–4613.89 | 0 | 93.6% | 1156.50 |
| 32 | `optimistic` | 4232.93 | 4288.04 | 3698.84 | 505.84–4297.99 | 970 | 93.6% | 1064.39 |
| 32 | `atomic` | 4770.62 | 4805.01 | 4182.39 | 420.14–4811.20 | 0 | 93.6% | 1377.64 |
| 500 | `for_update` | 6116.90 | 6255.70 | 5896.42 | 458.11–6284.76 | 0 | 0.0% | 0.00 |
| 500 | `optimistic` | 13468.46 | 13719.63 | 13281.14 | 595.81–13778.57 | 6691 | 0.0% | 0.00 |
| 500 | `atomic` | 10428.68 | 10640.85 | 10034.79 | 453.53–10698.99 | 0 | 0.0% | 0.00 |

The Go verifier reconciled every recorded response with its PostgreSQL ledger before this review. All bursts passed with zero oversells and zero deadlocks. The model received aggregate measurements only. It chose the priority and the metric. The control comes from a fixed list of experiments, and Go computes the table directly from the samples. The comparison alone cannot establish causation.
