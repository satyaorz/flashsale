package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/satyaorz/flashsale/internal/artifact"
	"github.com/satyaorz/flashsale/internal/experiment"
)

func dashboard(args []string) error {
	fs := flag.NewFlagSet("dashboard", flag.ContinueOnError)
	out := fs.String("out", "runs/compare.html", "offline HTML destination")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 || *out == "" {
		return errors.New("usage: flashsale dashboard [-out file.html] run.json.gz [more runs...]")
	}
	if err := distinctPaths(append([]string{*out}, fs.Args()...)...); err != nil {
		return err
	}
	var runs []*experiment.Run
	for _, path := range fs.Args() {
		r, err := artifact.Load(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		runs = append(runs, r)
	}
	d, err := artifact.NewDashboard(runs...)
	if err != nil {
		return err
	}
	if err := artifact.WriteFile(*out, d.HTML); err != nil {
		return err
	}
	fmt.Printf("Verified %d runs and wrote %s\n", len(runs), *out)
	return nil
}
