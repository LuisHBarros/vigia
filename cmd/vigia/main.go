// Command vigia is the Vigia control plane: it serves the HTTP API and,
// in later milestones, runs the scheduler, worker pool and alerting.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuisHBarros/vigia/internal/api"
	"github.com/LuisHBarros/vigia/internal/config"
)

func main() {
	if err := run(); err != nil {
		// The logger may not exist yet (bad config), so fall back to a plain JSON line.
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("vigia exited", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(log)

	if cfg.ChecksFile != "" {
		checks, loadErr := config.LoadChecks(cfg.ChecksFile)
		if loadErr != nil {
			return loadErr
		}
		log.Info("static checks loaded", "count", len(checks))
	}

	// SIGINT (Ctrl+C) and SIGTERM (docker stop, Kubernetes) cancel the root context.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// pgxpool connects lazily, so Vigia starts even while Postgres is still
	// coming up; /readyz reports 503 until the database answers.
	pool, err := pgxpool.New(ctx, cfg.DBURL)
	if err != nil {
		return fmt.Errorf("database pool: %w", err) // malformed URL, not an unreachable DB
	}
	defer pool.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", api.Healthz)
	mux.Handle("GET /readyz", api.Readyz(pool))

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	serveErr := make(chan error, 1)
	go func() {
		log.Info("http server listening", slog.String("addr", cfg.HTTPAddr), slog.Int("workers", cfg.Workers))
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		// The server stopped on its own (e.g. port already in use).
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		stop() // a second Ctrl+C now kills the process immediately
		log.Info("shutdown signal received, draining", slog.String("timeout", cfg.ShutdownTimeout.String()))
	}

	// ctx is already cancelled, so the drain needs a fresh deadline of its own.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("http shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}

	log.Info("shutdown complete")
	return nil
}
