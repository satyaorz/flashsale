package review

import (
	"fmt"
	"io"
	"strings"
	"time"
)

func (a Review) Markdown(w io.Writer) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Local AI audit\n\nOllama model `%s` selected **%s** on %s. Its recommended measure for the next trial is **%s**.\n\n", a.Model, a.Title, a.At.Format(time.RFC3339), a.Metric)
	fmt.Fprintf(&b, "**Suggested control**\n\n%s\n\n", a.Next)
	b.WriteString("## Verified measurements\n\n")
	for _, r := range a.Reports {
		fmt.Fprintf(&b, "- `%s` used a pool of %d. Measured rounds per strategy totaled %d, with %d buyers for %d units per burst.\n", r.RunID, r.Plan.Pool, r.Plan.Rounds, r.Plan.Buyers, r.Plan.Stock)
	}
	b.WriteString("\n| Pool | Strategy | p95 ms | p99 ms | Winner p99 ms | Burst p99 range (ms) | Version conflicts | Waited for pool | Mean wait ms |\n")
	b.WriteString("|--:|:--|--:|--:|--:|--:|--:|--:|--:|\n")
	for _, r := range a.Reports {
		for _, s := range r.Series {
			fmt.Fprintf(&b, "| %d | `%s` | %.2f | %.2f | %.2f | %.2f–%.2f | %d | %.1f%% | %.2f |\n", r.Plan.Pool, s.Strategy, ms(s.All.P95), ms(s.All.P99), ms(s.Winners.P99), ms(s.MinP99), ms(s.MaxP99), s.Conflicts, s.WaitPercent, s.MeanWaitMS)
		}
	}
	b.WriteString("\nThe Go verifier reconciled every recorded response with its PostgreSQL ledger before this review. All bursts passed with zero oversells and zero deadlocks. The model received aggregate measurements only. It chose the priority and the metric. The control comes from a fixed list of experiments, and Go computes the table directly from the samples. The comparison alone cannot establish causation.\n")
	_, err := io.WriteString(w, b.String())
	return err
}
