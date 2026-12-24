# Local AI audit

Ollama model `qwen2.5:1.5b` selected **Connection pool pressure** on 2026-12-28T14:45:55Z. Its recommended measure for the next trial is **p99 for buyers who obtained a ticket**.

**Suggested control**

Hold the workload fixed and vary only the pool size. Track mean pool wait alongside winner and overall p99.

## Verified measurements

- `bench-3LYWFEX23EQA2UJPVZ3NS4WLTU` used a pool of 32. Measured rounds per strategy totaled 12, with 500 buyers for 50 units per burst.
- `bench-FQQLC75RRLVKWNJUYICG2XZSCW` used a pool of 500. Measured rounds per strategy totaled 12, with 500 buyers for 50 units per burst.

| Pool | Strategy | p95 ms | p99 ms | Winner p99 ms | Burst p99 range (ms) | Version conflicts | Waited for pool | Mean wait ms |
|--:|:--|--:|--:|--:|--:|--:|--:|--:|
| 32 | `for_update` | 4585.85 | 4728.21 | 4338.22 | 578.19–4770.29 | 0 | 93.6% | 1106.37 |
| 32 | `optimistic` | 5736.28 | 5777.98 | 5207.65 | 339.08–5786.56 | 960 | 93.6% | 1576.27 |
| 32 | `atomic` | 9724.89 | 9750.36 | 9052.88 | 271.35–9755.78 | 0 | 93.6% | 1587.69 |
| 500 | `for_update` | 1338.86 | 1383.15 | 1107.33 | 762.07–1398.18 | 0 | 0.0% | 0.00 |
| 500 | `optimistic` | 1979.12 | 2184.39 | 1716.15 | 954.74–2229.46 | 7134 | 0.0% | 0.00 |
| 500 | `atomic` | 3683.93 | 3841.94 | 3492.34 | 719.39–3883.02 | 0 | 0.0% | 0.00 |

The Go verifier reconciled every recorded response with its PostgreSQL ledger before this review. All bursts passed with zero oversells and zero deadlocks. The model received aggregate measurements only. It chose the priority and the metric. The control comes from a fixed list of experiments, and Go computes the table directly from the samples. The comparison alone cannot establish causation.
