package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"github.com/satyaorz/flashsale/internal/artifact"
	"github.com/satyaorz/flashsale/internal/review"
)

func audit(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	in := fs.String("in", defaultRun, "raw benchmark evidence")
	compare := fs.String("compare", "", "optional second run with another pool size")
	model := fs.String("model", review.DefaultModel, "installed local Ollama model")
	out := fs.String("out", "runs/audit.md", "review destination")
	if err := parse(fs, args); err != nil {
		return err
	}
	if err := distinctPaths(*in, *compare, *out); err != nil {
		return err
	}
	if *out == "" || *in == "" {
		return errors.New("provide distinct input and output paths")
	}
	var reports []artifact.Report
	for _, path := range []string{*in, *compare} {
		if path == "" {
			continue
		}
		r, err := artifact.Load(path)
		if err != nil {
			return err
		}
		report, err := artifact.ReportFor(r)
		if err != nil {
			return err
		}
		reports = append(reports, report)
	}
	assessment, err := review.ReviewLocal(ctx, *model, reports)
	if err != nil {
		return err
	}
	if err := artifact.WriteFile(*out, assessment.Markdown); err != nil {
		return err
	}
	fmt.Printf("%s · %s\n%s\n", assessment.Title, *out, assessment.Metric)
	return nil
}
