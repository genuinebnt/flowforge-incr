// Command flowforge-worker runs tasks for a scheduler. Start as many as the
// work needs; they need no knowledge of one another.
//
// A worker has no database access. All it can do is what the internal API
// allows.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/jobs"
	"flowforge/internal/serviceauth"
	"flowforge/internal/telemetry"
	"flowforge/internal/workerapi"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	url := os.Getenv("FLOWFORGE_SCHEDULER_URL")
	if url == "" {
		return errors.New("FLOWFORGE_SCHEDULER_URL is not set")
	}
	host, _ := os.Hostname()
	name := envOr("FLOWFORGE_WORKER_NAME", fmt.Sprintf("%s-%d", host, os.Getpid()))
	concurrency, err := strconv.Atoi(envOr("FLOWFORGE_WORKER_CONCURRENCY", "4"))
	if err != nil || concurrency < 1 {
		return errors.New("FLOWFORGE_WORKER_CONCURRENCY must be a positive number")
	}
	ttl, err := time.ParseDuration(envOr("FLOWFORGE_LEASE_TTL", jobs.DefaultTTL.String()))
	if err != nil || ttl <= 0 {
		return errors.New("FLOWFORGE_LEASE_TTL must be a positive duration")
	}
	drainTimeout, err := time.ParseDuration(envOr("FLOWFORGE_DRAIN_TIMEOUT", "20s"))
	if err != nil {
		return errors.New("FLOWFORGE_DRAIN_TIMEOUT must be a duration")
	}

	source := &workerapi.Client{BaseURL: url}
	if config := os.Getenv("FLOWFORGE_SERVICE_KEYS"); config != "" {
		keys, err := serviceauth.ParseKeys(config)
		if err != nil {
			return err
		}
		source.Sign = keys.Signer(name, serviceauth.SchedulerAudience)
	}

	drain := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signals
		log.Info("draining", "timeout", drainTimeout.String())
		close(drain) // take no more jobs
		select {
		case <-time.After(drainTimeout):
		case <-signals: // asked twice: stop now
		}
		cancel()
	}()

	tracing, err := telemetry.NewTracing(ctx, "flowforge-worker")
	if err != nil {
		return err
	}
	defer func() {
		flush, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		if err := tracing.Shutdown(flush); err != nil {
			log.Warn("flush traces", "error", err)
		}
	}()

	fmt.Println("working as " + name)
	(&jobs.Worker{
		Name: name, Source: source, Runner: tracing.Runner("task.execute", engine.Sleeper),
		Concurrency: concurrency, TTL: ttl, Drain: drain, Log: log,
	}).Run(ctx)
	return nil
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
