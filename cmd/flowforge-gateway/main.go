// Command flowforge-gateway is the front door to several API servers.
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
	"strings"
	"syscall"
	"time"

	"flowforge/internal/gateway"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	err := run(ctx, log)
	stop()
	if err != nil {
		log.Error("gateway stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	backends := os.Getenv("FLOWFORGE_BACKENDS")
	if backends == "" {
		return errors.New("FLOWFORGE_BACKENDS is not set (comma-separated URLs)")
	}
	strategy, err := gateway.StrategyByName(envOr("FLOWFORGE_BALANCE", "least-connections"))
	if err != nil {
		return err
	}
	pool, err := gateway.NewPool(strings.Split(backends, ","), strategy)
	if err != nil {
		return err
	}
	interval, err := time.ParseDuration(envOr("FLOWFORGE_HEALTH_INTERVAL", "2s"))
	if err != nil || interval <= 0 {
		return errors.New("FLOWFORGE_HEALTH_INTERVAL must be a positive duration")
	}
	listener, err := net.Listen("tcp", envOr("FLOWFORGE_LISTEN", "127.0.0.1:8000"))
	if err != nil {
		return err
	}
	// Check once before serving, or the first requests would all be refused.
	pool.Check(ctx, &http.Client{Timeout: 2 * time.Second}, log)
	go pool.Watch(ctx, interval, log)

	maxInFlight, err := strconv.Atoi(envOr("FLOWFORGE_MAX_IN_FLIGHT", "500"))
	if err != nil || maxInFlight < 0 {
		return errors.New("FLOWFORGE_MAX_IN_FLIGHT must be a number")
	}
	g := &gateway.Gateway{Pool: pool, Log: log, MaxInFlight: maxInFlight}
	server := &http.Server{
		Handler: g.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 2 * time.Minute,
		// No write timeout: it would cut event streams. Backends limit each write.
	}
	fmt.Printf("listening on %s\n", listener.Addr())
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return server.Close() // open streams: close them, clients reconnect
	}
	return nil
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
