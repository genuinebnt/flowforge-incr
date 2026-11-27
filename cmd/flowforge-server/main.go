// Command flowforge-server serves the FlowForge HTTP API.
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
	"strconv"
	"syscall"
	"time"

	"flowforge/internal/api"
	"flowforge/internal/engine"
	"flowforge/internal/scheduler"
	"flowforge/internal/store/postgres"
)

const shutdownTimeout = 15 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop)
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	err := run(ctx, log)
	stop()
	if err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run starts the server and blocks until ctx is cancelled. It returns errors
// instead of exiting, so that every deferred cleanup runs.
func run(ctx context.Context, log *slog.Logger) error {
	// Cancelled on a signal, and also if this function returns for another reason.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	databaseURL := os.Getenv("FLOWFORGE_DATABASE_URL")
	if databaseURL == "" {
		return errors.New("FLOWFORGE_DATABASE_URL is not set")
	}
	// Listen on the loopback interface unless told otherwise. This server has no
	// authentication yet (step 16), so it must not be exposed by accident.
	address := envOr("FLOWFORGE_LISTEN", "127.0.0.1:8080")

	maxExecutions, err := strconv.Atoi(envOr("FLOWFORGE_MAX_EXECUTIONS", "8"))
	if err != nil || maxExecutions < 1 {
		return errors.New("FLOWFORGE_MAX_EXECUTIONS must be a positive number")
	}

	// One connection per running execution, plus headroom for API requests.
	// Without the headroom, long executions would starve every request.
	store, err := postgres.Open(ctx, databaseURL, postgres.WithMinPoolSize(maxExecutions+8))
	if err != nil {
		return err
	}
	defer store.Close()

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	executor := &engine.Executor{Store: store, Runner: engine.Sleeper}
	dispatcher := &scheduler.Dispatcher{
		Unfinished: func(ctx context.Context) ([]scheduler.Work, error) {
			pending, err := store.Unfinished(ctx)
			work := make([]scheduler.Work, len(pending))
			for i, p := range pending {
				work[i] = scheduler.Work{ID: p.ID, CancelRequested: p.CancelRequested}
			}
			return work, err
		},
		Execute:       executor.Execute,
		MaxConcurrent: maxExecutions,
		PollInterval:  500 * time.Millisecond,
		RetryDelay:    time.Second,
		Log:           log,
	}
	dispatching := make(chan struct{})
	go func() { defer close(dispatching); dispatcher.Run(ctx) }()
	// Deferred calls run in reverse order: this waits for executions to stop
	// before the store, deferred earlier, is closed.
	defer func() { cancel(); <-dispatching }()

	server := &http.Server{
		Handler: (&api.Server{Store: store, Log: log, Wake: dispatcher.Wake}).Handler(),
		// Without timeouts a slow or idle client holds a connection forever.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	// The real address is printed because the port may have been 0 ("any").
	fmt.Printf("listening on %s\n", listener.Addr())

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	// Shutdown stops accepting connections and waits for requests in progress.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
