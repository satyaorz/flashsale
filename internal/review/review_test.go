package review

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/satyaorz/flashsale/internal/artifact"
	"github.com/satyaorz/flashsale/internal/experiment"
	"github.com/satyaorz/flashsale/internal/sale"
)

func TestConstrainedReview(t *testing.T) {
	const good = `{"area":"pool","metric":"winner_p99"}`
	for _, answer := range []string{
		good,
		`{"area":"pool","metric":"invented"}`,
		`{"area":"mix","metric":"37%"}`,
		`{"area":"other","metric":"winner_p99"}`,
		`{"area":"pool","metric":"all_p99","verdict":true}`,
		good + "{}",
	} {
		t.Run(answer, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, err := io.ReadAll(r.Body)
				if err != nil || !strings.Contains(string(b), "optimistic") || strings.Contains(string(b), "PRIVATE") {
					t.Error("wrong aggregate prompt")
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"done": true, "message": map[string]string{"content": answer}})
			}))
			defer s.Close()
			reports := []artifact.Report{{
				RunID: "PRIVATE-run", Environment: experiment.Environment{Go: "PRIVATE-env"},
				Series: []artifact.Series{{Stats: experiment.Stats{Strategy: sale.Optimistic, Conflicts: 123}}},
			}}
			selected, err := ask(t.Context(), s.Client(), s.URL, DefaultModel, reports)
			if answer == good {
				if err != nil {
					t.Fatal(err)
				}
				var out strings.Builder
				if err := selected.Markdown(&out); err != nil || !strings.Contains(out.String(), "123") ||
					!strings.Contains(out.String(), "p99 for buyers") || selected.Title != "Connection pool pressure" {
					t.Fatal(out.String(), err)
				}
			} else if err == nil {
				t.Fatal("accepted unsupported model output")
			}
		})
	}
}

func TestCompareRequiresMatchingWorkload(t *testing.T) {
	a := artifact.Report{Plan: experiment.Plan{Buyers: 500, Pool: 32}}
	b := artifact.Report{Plan: experiment.Plan{Buyers: 50, Pool: 500}}
	for _, pair := range [][]artifact.Report{nil, {a, a}, {a, b}} {
		if _, err := ask(t.Context(), nil, "", DefaultModel, pair); err == nil {
			t.Fatal("accepted incomparable runs")
		}
	}
}
