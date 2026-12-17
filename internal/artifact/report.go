package artifact

import (
	_ "embed"
	"io"
	"text/template"
	"time"

	"github.com/satyaorz/flashsale/internal/experiment"
	"github.com/satyaorz/flashsale/internal/sale"
)

type Series struct {
	experiment.Stats
	MinPeak     int64
	MinP99      int64
	MaxP99      int64
	WaitPercent float64
	MeanWaitMS  float64
}

type Round struct {
	Number int
	experiment.Stats
}

type Report struct {
	RunID       string
	Started     string
	Plan        experiment.Plan
	Environment experiment.Environment
	Bursts      int
	Requests    int
	Series      []Series
	Rounds      []Round
}

// ReportFor refuses incomplete evidence before deriving any presentation data.
func ReportFor(r *experiment.Run) (Report, error) {
	if err := r.Check(); err != nil {
		return Report{}, err
	}
	report := Report{
		RunID: r.ID, Started: r.Started.UTC().Format(time.RFC3339),
		Plan: r.Plan, Environment: r.Environment,
	}
	for _, t := range r.Trials {
		if t.Round <= 0 {
			continue
		}
		st := experiment.Summarize([]experiment.Trial{t}, t.Strategy)
		report.Rounds = append(report.Rounds, Round{t.Round, st})
		report.Bursts++
		report.Requests += st.All.N
	}
	for _, strategy := range sale.Strategies() {
		st := experiment.Summarize(r.Trials, strategy)
		line := Series{Stats: st, MinPeak: st.Peak, MinP99: st.All.Max}
		line.WaitPercent = 100 * float64(st.Waits) / float64(st.All.N)
		line.MeanWaitMS = millis(st.WaitNS) / float64(st.All.N)
		for _, round := range report.Rounds {
			if round.Strategy != strategy {
				continue
			}
			line.MinPeak = min(line.MinPeak, round.Peak)
			line.MinP99 = min(line.MinP99, round.All.P99)
			line.MaxP99 = max(line.MaxP99, round.All.P99)
		}
		report.Series = append(report.Series, line)
	}
	return report, nil
}

func millis(ns int64) float64 { return float64(ns) / float64(time.Millisecond) }

//go:embed report.md.tmpl
var markdownSource string

var markdown = template.Must(template.New("report").Funcs(template.FuncMap{"ms": millis}).Parse(markdownSource))

func (r Report) Markdown(w io.Writer) error { return markdown.Execute(w, r) }
