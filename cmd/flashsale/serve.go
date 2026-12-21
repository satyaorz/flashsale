package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/satyaorz/flashsale/internal/httpapi"
)

func serve(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8088", "HTTP listen address")
	install := fs.Bool("migrate", false, "install the schema before serving")
	size := fs.Int("pool", 32, "maximum PostgreSQL connections")
	if err := parse(fs, args); err != nil {
		return err
	}
	svc, closeService, err := openService(ctx, *size)
	if err != nil {
		return err
	}
	defer closeService()
	if *install {
		migration, cancel := context.WithTimeout(ctx, 15*time.Second)
		err := svc.Store.Migrate(migration)
		cancel()
		if err != nil {
			return err
		}
	}
	if err := svc.Cache.Ping(ctx); err != nil {
		slog.Warn("Redis unavailable, falling back to PostgreSQL")
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	slog.Info("serving flashsale", "address", listener.Addr(), "pool", *size)
	return listen(ctx, listener, httpapi.New(svc, slog.Default()))
}

func listen(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := httpapi.Server(handler)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
