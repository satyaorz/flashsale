package main

import (
	"errors"
	"flag"
	"testing"
)

func TestCommandValidation(t *testing.T) {
	for _, args := range [][]string{nil, {"other"}, {"serve", "extra"}, {"serve", "-pool=0"}, {"migrate", "extra"}} {
		if err := run(t.Context(), args); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
	if err := run(t.Context(), []string{"serve", "--help"}); !errors.Is(err, flag.ErrHelp) {
		t.Fatal(err)
	}
}
