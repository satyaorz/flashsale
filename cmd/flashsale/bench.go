package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/satyaorz/flashsale/internal/artifact"
	"github.com/satyaorz/flashsale/internal/experiment"
	"github.com/satyaorz/flashsale/internal/sale"
)

const defaultRun = "runs/latest.json.gz"

func bench(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	var p experiment.Plan
	fs.IntVar(&p.Buyers, "buyers", 500, "unique concurrent buyers per burst")
	fs.IntVar(&p.Stock, "stock", 50, "units available at the start of each burst")
	fs.IntVar(&p.Pool, "pool", 32, "maximum PostgreSQL connections")
	fs.IntVar(&p.Rounds, "rounds", 6, "measured bursts per strategy")
	fs.IntVar(&p.Warmups, "warmups", 1, "warm-up rounds excluded from the summary")
	out := fs.String("out", defaultRun, "evidence path (.json or .json.gz)")
	if err := parse(fs, args); err != nil {
		return err
	}
	if err := p.Validate(); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("missing output path")
	}
	svc, closeService, err := openService(ctx, p.Pool)
	if err != nil {
		return err
	}
	defer closeService()
	r, err := experiment.Execute(ctx, p, svc, slog.Default())
	if r == nil {
		return err
	}
	path := *out
	if err != nil {
		base := strings.TrimSuffix(strings.TrimSuffix(path, ".gz"), ".json")
		path = base + "." + r.ID + ".failed.json.gz"
	}
	if saveErr := artifact.Save(path, r); saveErr != nil {
		return errors.Join(err, saveErr)
	}
	fmt.Fprintln(os.Stderr, "Evidence saved to", path)
	if err != nil {
		return err
	}
	return summary(r)
}

func verify(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	live := fs.Bool("live", false, "also compare all receipts with the original PostgreSQL database")
	in := fs.String("in", defaultRun, "evidence path (.json or .json.gz)")
	md := fs.String("md", "", "also write a Markdown report")
	html := fs.String("html", "", "write a self-contained interactive report")
	compare := fs.String("compare", "", "second run with a different pool size for the interactive report")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *compare != "" && *html == "" {
		return errors.New("-compare requires -html")
	}
	if err := distinctPaths(*in, *compare, *md, *html); err != nil {
		return err
	}
	r, err := artifact.Load(*in)
	if err != nil {
		return err
	}
	runs := []*experiment.Run{r}
	if *compare != "" {
		other, err := artifact.Load(*compare)
		if err != nil {
			return err
		}
		runs = append(runs, other)
	}
	if *live {
		if err := checkLive(ctx, runs); err != nil {
			return err
		}
	}
	if *html != "" {
		d, err := artifact.NewDashboard(runs...)
		if err != nil {
			return err
		}
		if err := artifact.WriteFile(*html, d.HTML); err != nil {
			return err
		}
	}
	if *md != "" {
		report, err := artifact.ReportFor(r)
		if err != nil {
			return err
		}
		if err := artifact.WriteFile(*md, report.Markdown); err != nil {
			return err
		}
	}
	return summary(r)
}

func summary(r *experiment.Run) error {
	fmt.Printf("Verified %s · rounds %d · buyers %d · strategies %d · stock %d · pool %d\n",
		r.ID, r.Plan.Rounds, r.Plan.Buyers, len(sale.Strategies()), r.Plan.Stock, r.Plan.Pool)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "strategy\treserved\tsold out\toversold\tp95 ms\tp99 ms\tconflicts\tdeadlocks"); err != nil {
		return err
	}
	for _, strategy := range sale.Strategies() {
		s := experiment.Summarize(r.Trials, strategy)
		if _, err := fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%.3f\t%.3f\t%d\t%d\n", strategy, s.Winners.N, s.Losers.N, s.Oversold,
			float64(s.All.P95)/float64(time.Millisecond), float64(s.All.P99)/float64(time.Millisecond), s.Conflicts, s.Deadlocks); err != nil {
			return err
		}
	}
	return w.Flush()
}

func distinctPaths(paths ...string) error {
	seen := make(map[string]bool)
	for _, path := range paths {
		if path == "" {
			continue
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if seen[abs] {
			return errors.New("evidence and output paths must be distinct")
		}
		seen[abs] = true
	}
	return nil
}
