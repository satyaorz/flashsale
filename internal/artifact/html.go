package artifact

import (
	_ "embed"
	"errors"
	"html/template"
	"io"

	"github.com/satyaorz/flashsale/internal/experiment"
	"github.com/satyaorz/flashsale/internal/sale"
)

// MatchedPlans keeps the stock, demand, and number of repetitions fixed when
// comparing different pool sizes. Host conditions can still vary across runs.
func MatchedPlans(p, q experiment.Plan) bool {
	if p.Pool == q.Pool {
		return false
	}
	p.Pool = q.Pool
	return p == q
}

type chartTrial struct {
	Round     int
	Strategy  sale.Strategy
	Reserved  []int64
	SoldOut   []int64
	Conflicts int64
	Waits     int64
	WaitNS    int64
	Peak      int64
	Oversold  int
	Deadlocks int64
}

type profile struct {
	ID          string
	Date        string
	Pool        int
	Pass        int
	Environment experiment.Environment
	Trials      []chartTrial
}

type Dashboard struct {
	Plan   experiment.Plan
	Runs   []profile
	Passes int
}

func NewDashboard(runs ...*experiment.Run) (Dashboard, error) {
	if len(runs) == 0 {
		return Dashboard{}, errors.New("expected benchmark evidence")
	}
	d := Dashboard{Plan: runs[0].Plan}
	counts := make(map[int]int)
	envs := make(map[int]experiment.Environment)
	seen := make(map[string]bool)
	for _, r := range runs {
		if err := r.Check(); err != nil {
			return Dashboard{}, err
		}
		if d.Plan != r.Plan && !MatchedPlans(d.Plan, r.Plan) {
			return Dashboard{}, errors.New("only the pool size may differ across plans")
		}
		if seen[r.ID] {
			return Dashboard{}, errors.New("duplicate benchmark run")
		}
		seen[r.ID] = true
		pool := r.Plan.Pool
		if env, ok := envs[pool]; ok && env != r.Environment {
			return Dashboard{}, errors.New("runtime changed between passes for the same pool")
		}
		envs[pool] = r.Environment
		counts[pool]++
		p := profile{ID: r.ID, Pass: counts[pool], Date: r.Started.UTC().Format("02 Jan 2006 · 15:04 UTC"), Pool: r.Plan.Pool, Environment: r.Environment}
		for _, t := range r.Trials {
			if t.Round <= 0 {
				continue
			}
			c := chartTrial{
				Round: t.Round, Strategy: t.Strategy, Reserved: []int64{}, SoldOut: []int64{},
				Conflicts: t.Metrics.Conflicts, Waits: t.Database.Waits, WaitNS: t.Database.WaitNS,
				Peak: t.Metrics.Peak, Oversold: t.Ledger.Audit().Oversold, Deadlocks: t.Metrics.Deadlocks,
			}
			for _, s := range t.Samples {
				if s.Outcome == sale.Reserved {
					c.Reserved = append(c.Reserved, s.LatencyNS)
				} else {
					c.SoldOut = append(c.SoldOut, s.LatencyNS)
				}
			}
			p.Trials = append(p.Trials, c)
		}
		d.Runs = append(d.Runs, p)
	}
	d.Passes = counts[d.Plan.Pool]
	for _, n := range counts {
		if n != d.Passes {
			return Dashboard{}, errors.New("each pool size must have the same number of passes")
		}
	}
	return d, nil
}

//go:embed dashboard.html
var htmlSource string
var dashboard = template.Must(template.New("dashboard").Parse(htmlSource))

func (d Dashboard) HTML(w io.Writer) error { return dashboard.Execute(w, d) }
