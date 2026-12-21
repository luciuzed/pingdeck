package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pingdeck/internal/api"
	"pingdeck/internal/checker"
	"pingdeck/internal/config"
	"pingdeck/internal/store"
)

var commit = "dev"
var buildTime = "unknown"

func main() {
	if err := run(); err != nil {
		slog.Error("pingdeck stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	options := &slog.HandlerOptions{Level: cfg.LogLevel}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, options)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startup, cancel := context.WithTimeout(ctx, 30*time.Second)
	db, err := store.Open(startup, cfg.DatabaseURL)
	cancel()
	if err != nil {
		return err
	}

	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("closing database", "error", err)
		}
	}()

	if cfg.SeedDemo {
		seedCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := db.SeedDemo(seedCtx)
		cancel()
		if err != nil {
			return err
		}
	}

	listener, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		return err
	}

	checkCtx, stopChecks := context.WithCancel(ctx)
	checksDone := make(chan struct{})
	go func() {
		defer close(checksDone)
		checker.Run(checkCtx, db, cfg.Port, cfg.RetentionDays)
	}()
	defer func() {
		stopChecks()
		<-checksDone
	}()

	return serve(ctx, listener, api.New(db, cfg.AdminToken, commit, buildTime))
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	srv := &http.Server{
		Addr:              listener.Addr().String(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	done := make(chan error, 1)
	go func() {
		slog.Info("starting API", "addr", srv.Addr)
		done <- srv.Serve(listener)
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			return err
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
