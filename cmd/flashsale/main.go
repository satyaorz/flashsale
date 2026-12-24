package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/satyaorz/flashsale/internal/inventory"
	"github.com/satyaorz/flashsale/internal/postgres"
)

const usage = `usage: flashsale <command> [options]
  migrate    install the PostgreSQL schema
  serve      run the HTTP API (default 127.0.0.1:8088)
  bench      compare all strategies over loopback HTTP
  verify     check a saved run offline
  dashboard  combine matching runs in one offline HTML file
  audit      ask a local Ollama model to prioritize a follow-up

Use flashsale <command> -h for flags. DATABASE_URL and REDIS_URL default to Compose`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "flashsale:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Println(usage)
		return nil
	case "migrate":
		if len(args) > 1 {
			return errors.New("usage: flashsale migrate")
		}
		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		db, err := postgres.Open(ctx, env("DATABASE_URL", postgres.LocalURL), 1)
		if err != nil {
			return err
		}
		defer db.Close()
		return (postgres.Store{DB: db}).Migrate(ctx)
	case "dashboard":
		return dashboard(args[1:])
	case "audit":
		return audit(ctx, args[1:])
	case "bench":
		return bench(ctx, args[1:])
	case "verify":
		return verify(ctx, args[1:])
	case "serve":
		return serve(ctx, args[1:])
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func parse(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	return nil
}

func openService(ctx context.Context, size int) (inventory.Service, func(), error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	db, err := postgres.Open(ctx, env("DATABASE_URL", postgres.LocalURL), size)
	if err != nil {
		return inventory.Service{}, nil, err
	}
	cache, err := inventory.OpenCache(env("REDIS_URL", inventory.LocalRedis))
	if err != nil {
		db.Close()
		return inventory.Service{}, nil, err
	}
	return inventory.Service{Store: postgres.Store{DB: db}, Cache: cache}, func() {
		_ = cache.Close()
		db.Close()
	}, nil
}
