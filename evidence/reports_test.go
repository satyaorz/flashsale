// Package evidence replays the full checked-in experiments without service access.
package evidence

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/satyaorz/flashsale/internal/artifact"
	"github.com/satyaorz/flashsale/internal/experiment"
	"github.com/satyaorz/flashsale/internal/sale"
)

func TestPublishedResults(t *testing.T) {
	seen := map[string]bool{}
	byPool := map[int][]experiment.Trial{}
	var runs []*experiment.Run
	for _, dir := range []string{"first", "repeat"} {
		var pair []*experiment.Run
		for _, pool := range []int{32, 500} {
			base := filepath.Join(dir, fmt.Sprintf("pool-%d", pool))
			run, err := artifact.Load(base + ".json.gz")
			if err != nil {
				t.Fatal(base, err)
			}
			plan := experiment.Plan{Buyers: 500, Stock: 50, Warmups: 1, Rounds: 12, Pool: pool}
			if seen[run.ID] || run.Plan != plan {
				t.Fatal("unexpected plan or duplicate run", base, run.ID)
			}
			// The common launch signal is only the intention. Check actual
			// per-client timings to establish a shared in-flight interval.
			for _, trial := range run.Trials {
				if trial.Round <= 0 {
					continue
				}
				lastDispatch, firstFinish := int64(0), trial.ElapsedNS
				for _, s := range trial.Samples {
					lastDispatch = max(lastDispatch, s.DispatchNS)
					firstFinish = min(firstFinish, s.LatencyNS)
				}
				if lastDispatch >= firstFinish {
					t.Fatalf("buyers did not all overlap in %s", trial.Ledger.Sale.ID)
				}
			}
			seen[run.ID] = true
			byPool[pool] = append(byPool[pool], run.Trials...)
			pair = append(pair, run)
			report, err := artifact.ReportFor(run)
			if err != nil {
				t.Fatal(err)
			}
			var md bytes.Buffer
			if err := report.Markdown(&md); err != nil {
				t.Fatal(err)
			}
			sameFile(t, base+".md", md.Bytes())
		}
		if (dir == "first") != pair[0].Started.Before(pair[1].Started) {
			t.Fatal("pool order did not reverse")
		}
		runs = append(runs, pair...)
	}
	d, err := artifact.NewDashboard(runs...)
	if err != nil {
		t.Fatal(err)
	}
	var html bytes.Buffer
	if err := d.HTML(&html); err != nil {
		t.Fatal(err)
	}
	sameFile(t, "compare.html", html.Bytes())
	if _, err := artifact.NewDashboard(runs[0], runs[0]); err == nil {
		t.Fatal("the same run was counted twice")
	}
	if _, err := artifact.NewDashboard(runs[:3]...); err == nil {
		t.Fatal("unbalanced passes were accepted")
	}

	// Combine individual samples across both passes. Each strategy has
	// 12,000 timed responses per pool size.
	for _, pool := range []int{32, 500} {
		for _, strategy := range sale.Strategies() {
			s := experiment.Summarize(byPool[pool], strategy)
			if s.Trials != 24 || s.All.N != 12_000 || s.Winners.N != 1200 || s.Losers.N != 10800 || s.Oversold != 0 || s.Deadlocks != 0 {
				t.Fatal(s)
			}
			t.Logf("pool=%d strategy=%s N=%d reserved=%d sold_out=%d p95=%.3fms p99=%.3fms oversold=%d deadlocks=%d conflicts=%d",
				pool, strategy, s.All.N, s.Winners.N, s.Losers.N, float64(s.All.P95)/1e6, float64(s.All.P99)/1e6, s.Oversold, s.Deadlocks, s.Conflicts)
		}
	}
}

func sameFile(t *testing.T, path string, got []byte) {
	t.Helper()
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(want, got) {
		t.Fatalf("recomputed report differs from %s", path)
	}
}
