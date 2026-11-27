// Command flowforge-server serves the FlowForge HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	cloudtasksapi "cloud.google.com/go/cloudtasks/apiv2"

	"flowforge/internal/analysis"
	"flowforge/internal/api"
	"flowforge/internal/auth"
	"flowforge/internal/broker"
	"flowforge/internal/cloudtasks"
	"flowforge/internal/engine"
	"flowforge/internal/jobs"
	"flowforge/internal/outbox"
	"flowforge/internal/ratelimit"
	"flowforge/internal/scheduler"
	"flowforge/internal/serviceauth"
	"flowforge/internal/store/postgres"
	"flowforge/internal/telemetry"
	"flowforge/internal/workerapi"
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
	databaseURL := os.Getenv("FLOWFORGE_DATABASE_URL")
	if databaseURL == "" {
		return errors.New("FLOWFORGE_DATABASE_URL is not set")
	}
	// Listen on the loopback interface unless told otherwise.
	address := envOr("FLOWFORGE_LISTEN", "127.0.0.1:8080")
	tokens, err := loadTokens(log)
	if err != nil {
		return err
	}

	maxExecutions, err := positive("FLOWFORGE_MAX_EXECUTIONS", 8)
	if err != nil {
		return err
	}

	var local *ratelimit.Limiter
	if config := envOr("FLOWFORGE_RATE_LIMIT", "50:100"); config != "off" {
		if local, err = ratelimit.Parse(config); err != nil {
			return err
		}
	}
	limitStore := envOr("FLOWFORGE_RATE_LIMIT_STORE", "local")
	if limitStore != "local" && limitStore != "shared" {
		return errors.New("FLOWFORGE_RATE_LIMIT_STORE must be local or shared")
	}

	var proxies []netip.Prefix
	if config := os.Getenv("FLOWFORGE_TRUSTED_PROXIES"); config != "" {
		for _, raw := range strings.Split(config, ",") {
			prefix, err := netip.ParsePrefix(strings.TrimSpace(raw))
			if err != nil {
				return fmt.Errorf("FLOWFORGE_TRUSTED_PROXIES: %w", err)
			}
			proxies = append(proxies, prefix)
		}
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
	parallelism, err := positive("FLOWFORGE_MAX_PARALLEL_TASKS", engine.DefaultParallelism)
	if err != nil {
		return err
	}
	workers, err := positive("FLOWFORGE_WORKERS", 16)
	if err != nil {
		return err
	}
	drainTimeout, err := time.ParseDuration(envOr("FLOWFORGE_DRAIN_TIMEOUT", "20s"))
	if err != nil || drainTimeout < 0 {
		return errors.New("FLOWFORGE_DRAIN_TIMEOUT must be a duration such as 20s")
	}
	drain := make(chan struct{}) // closed to begin a gentle stop
	heartbeat, err := time.ParseDuration(envOr("FLOWFORGE_STREAM_HEARTBEAT", "15s"))
	if err != nil || heartbeat <= 0 {
		return errors.New("FLOWFORGE_STREAM_HEARTBEAT must be a positive duration")
	}
	policy, err := analysis.PolicyByName(envOr("FLOWFORGE_SCHEDULING_POLICY", analysis.CriticalPathFirst.Name))
	if err != nil {
		return err
	}
	capacity, err := positive("FLOWFORGE_EXECUTION_CAPACITY", 8)
	if err != nil {
		return err
	}
	// "local" runs tasks inside this process. "queue" hands them to workers.
	var runner engine.Runner
	switch mode := envOr("FLOWFORGE_RUNNER", "local"); mode {
	case "local":
		runner = engine.Sleeper
	case "queue":
		runner = &jobs.Runner{Queue: store}
	default:
		return fmt.Errorf("unknown FLOWFORGE_RUNNER %q", mode)
	}
	embedded, err := strconv.Atoi(envOr("FLOWFORGE_EMBEDDED_WORKERS", "0"))
	if err != nil || embedded < 0 {
		return errors.New("FLOWFORGE_EMBEDDED_WORKERS must be a number")
	}
	executor := &engine.Executor{
		Capacity: capacity,
		Policy:   policy,
		Drain:    drain,
		Store:    store, Runner: runner, MaxParallel: parallelism,
		// One pool for the whole server: the real limit on work in progress.
		Workers: make(chan struct{}, workers),
	}
	if raw := os.Getenv("FLOWFORGE_PARK_AFTER"); raw != "" {
		if executor.ParkAfter, err = time.ParseDuration(raw); err != nil || executor.ParkAfter <= 0 {
			return errors.New("FLOWFORGE_PARK_AFTER must be a positive duration")
		}
	}
	wakeToken := os.Getenv("FLOWFORGE_WAKE_TOKEN")
	// With Cloud Tasks, something outside holds the timer for parked work.
	if queue := os.Getenv("FLOWFORGE_CLOUD_TASKS_QUEUE"); queue != "" {
		url := os.Getenv("FLOWFORGE_WAKE_URL")
		if url == "" || wakeToken == "" {
			return errors.New("Cloud Tasks needs FLOWFORGE_WAKE_URL and FLOWFORGE_WAKE_TOKEN")
		}
		client, err := cloudtasksapi.NewClient(ctx)
		if err != nil {
			return fmt.Errorf("connect to Cloud Tasks: %w", err)
		}
		defer client.Close()
		waker := &cloudtasks.Waker{Client: client, Queue: queue, URL: url, Token: wakeToken,
			ServiceAccount: os.Getenv("FLOWFORGE_WAKE_SERVICE_ACCOUNT")}
		executor.OnPark = func(ctx context.Context, id string, after time.Duration) {
			call, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			// Not fatal: the wake time is stored, so a poll will find it.
			if err := waker.Wake(call, id, time.Now().Add(after)); err != nil {
				log.Error("schedule wake-up", "execution_id", id, "error", err)
			}
		}
	}
	metrics := telemetry.New()
	tracing, err := telemetry.NewTracing(ctx, "flowforge-server")
	if err != nil {
		return err
	}
	defer flushTraces(tracing, log)
	executor.Runner = tracing.Runner("task.run", metrics.Runner(executor.Runner))
	backlog := func(read func(context.Context) (int, time.Duration, error)) func(context.Context) (telemetry.Backlog, error) {
		return func(ctx context.Context) (telemetry.Backlog, error) {
			count, oldest, err := read(ctx)
			return telemetry.Backlog{Count: count, Oldest: oldest}, err
		}
	}
	metrics.WatchBacklogs(telemetry.Backlogs{"jobs": backlog(store.JobBacklog), "outbox": backlog(store.OutboxBacklog)})
	dispatcher := &scheduler.Dispatcher{
		Unfinished: func(ctx context.Context) ([]scheduler.Work, error) {
			pending, err := store.Unfinished(ctx)
			work := make([]scheduler.Work, len(pending))
			for i, p := range pending {
				work[i] = scheduler.Work{ID: p.ID, CancelRequested: p.CancelRequested}
			}
			return work, err
		},
		Execute:       metrics.Execute(executor.Execute),
		MaxConcurrent: maxExecutions,
		PollInterval:  500 * time.Millisecond,
		RetryDelay:    time.Second,
		Log:           log,
		Drain:         drain,
	}
	// The work does not stop when the signal arrives: it gets a chance to
	// finish first. So it has its own context.
	workCtx, stopWork := context.WithCancel(context.Background())
	dispatching := make(chan struct{})
	go func() { defer close(dispatching); dispatcher.Run(workCtx) }()
	// Deferred calls run in reverse order: this waits for executions to stop
	// before the store, deferred earlier, is closed.
	defer func() { stopWork(); <-dispatching }()

	// startBackground runs a loop until the server stops, and waits for it before
	// the store closes. It uses workCtx, so it keeps working while executions
	// drain and their last events are written.
	var closePublisher func() error
	defer func() {
		if closePublisher != nil {
			if err := closePublisher(); err != nil {
				log.Warn("close publisher", "error", err)
			}
		}
	}()
	var background sync.WaitGroup
	startBackground := func(loop func(context.Context)) {
		background.Go(func() { loop(workCtx) })
	}
	defer func() { stopWork(); background.Wait() }()

	if embedded > 0 {
		// Workers inside the server: the queue's behaviour with one process.
		worker := &jobs.Worker{Name: "embedded", Source: store, Runner: engine.Sleeper,
			Concurrency: embedded, Log: log}
		startBackground(worker.Run)
	}

	switch publisher := envOr("FLOWFORGE_PUBLISHER", "off"); publisher {
	case "off": // messages accumulate until a relay is configured
	case "stderr":
		relay := &outbox.Relay{Source: store, Publisher: &outbox.WriterPublisher{W: os.Stderr}, Log: log}
		startBackground(relay.Run)
	case "pubsub":
		project, topic := os.Getenv("FLOWFORGE_PUBSUB_PROJECT"), envOr("FLOWFORGE_PUBSUB_TOPIC", "flowforge-events")
		if project == "" {
			return errors.New("FLOWFORGE_PUBSUB_PROJECT is not set")
		}
		// Creating resources at startup is a local convenience. In production the
		// server should not have permission to do it.
		if os.Getenv("PUBSUB_EMULATOR_HOST") != "" {
			if err := broker.EnsureTopology(ctx, project, topic, "flowforge-audit"); err != nil {
				return err
			}
		}
		publisher, err := broker.NewPublisher(ctx, project, topic)
		if err != nil {
			return err
		}
		// Deferred before the background loops are waited for, so it runs after.
		closePublisher = publisher.Close
		relay := &outbox.Relay{Source: store, Publisher: publisher, Log: log}
		startBackground(relay.Run)
	default:
		return fmt.Errorf("unknown FLOWFORGE_PUBLISHER %q", publisher)
	}

	var limit api.Limiter // stays a nil interface when limiting is off
	switch {
	case local == nil:
	case limitStore == "local":
		limit = ratelimit.Local{Limiter: local}
	default:
		rate, burst := local.Settings()
		shared := store.RateLimiter(rate, burst)
		limit = shared
		startBackground(func(ctx context.Context) {
			ticker := time.NewTicker(10 * time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if err := store.SweepRateBuckets(ctx, time.Hour); err != nil {
						log.Warn("sweep rate buckets", "error", err)
					}
				}
			}
		})
	}

	server := &http.Server{
		Handler: (&api.Server{
			Store: store, Log: log, Wake: dispatcher.Wake, Tokens: tokens, RateLimit: limit,
			Policy: policy, MaxParallel: parallelism, TrustedProxies: proxies, WakeToken: wakeToken,
			Wrap: tracing.HTTP,
			Measure: func(ctx context.Context, route string, status int, took time.Duration) {
				metrics.Request(route, status, took)
				tracing.Route(ctx, route, status)
			},
			Drain:           drain,
			StreamHeartbeat: heartbeat,
			// Ten failed sign-ins, then one more every ten seconds.
			AuthFailures: ratelimit.New(0.1, 10, nil),
		}).Handler(),
		// Without timeouts a slow or idle client holds a connection forever.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	// The real address is printed because the port may have been 0 ("any").
	fmt.Printf("listening on %s\n", listener.Addr())

	failed := make(chan error, 3)
	go func() { failed <- server.Serve(listener) }()

	// Metrics have their own port, which should be reachable only by monitoring.
	if address := os.Getenv("FLOWFORGE_ADMIN_LISTEN"); address != "" {
		adminListener, err := net.Listen("tcp", address)
		if err != nil {
			return err
		}
		mux := http.NewServeMux()
		mux.Handle("GET /metrics", metrics.Handler())
		admin := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		defer func() { _ = admin.Close() }()
		log.Info("metrics listening", "address", adminListener.Addr().String())
		go func() { failed <- admin.Serve(adminListener) }()
	}

	// The internal API for workers is off unless given its own address.
	if address := os.Getenv("FLOWFORGE_INTERNAL_LISTEN"); address != "" {
		handler := workerapi.Handler(store, log)
		// Like the public API, it fails closed.
		if config := os.Getenv("FLOWFORGE_SERVICE_KEYS"); config != "" {
			keys, err := serviceauth.ParseKeys(config)
			if err != nil {
				return err
			}
			handler = keys.Require(serviceauth.SchedulerAudience, handler)
		} else if os.Getenv("FLOWFORGE_SERVICE_AUTH") != "disabled" {
			return errors.New("set FLOWFORGE_SERVICE_KEYS, or FLOWFORGE_SERVICE_AUTH=disabled")
		}
		internalListener, err := net.Listen("tcp", address)
		if err != nil {
			return err
		}
		internal := &http.Server{
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second,
			WriteTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute,
		}
		// It stays up while executions drain: their workers still need it.
		defer func() { _ = internal.Close() }()
		fmt.Printf("internal listening on %s\n", internalListener.Addr())
		go func() { failed <- internal.Serve(internalListener) }()
	}

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	// Shutting down, in order:
	//  1. report not ready, and start no more executions or tasks;
	//  2. give running tasks until the deadline to finish and be saved;
	//  3. cancel whatever is left, which stays resumable;
	//  4. stop the HTTP server, which answered requests all along.
	log.Info("draining", "timeout", drainTimeout.String())
	close(drain)
	select {
	case <-dispatching:
	case <-time.After(drainTimeout):
		log.Warn("drain timed out; interrupting running tasks")
		stopWork()
		<-dispatching
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelShutdown()
	return server.Shutdown(shutdownCtx)
}

// loadTokens fails closed. A forgotten variable must not silently produce an
// open server, so running without authentication has to be asked for.
func loadTokens(log *slog.Logger) (*auth.Tokens, error) {
	config := os.Getenv("FLOWFORGE_API_TOKENS")
	disabled := os.Getenv("FLOWFORGE_AUTH") == "disabled"
	switch {
	case disabled && config != "":
		return nil, errors.New("set either FLOWFORGE_API_TOKENS or FLOWFORGE_AUTH=disabled, not both")
	case disabled:
		log.Warn("authentication is disabled: anyone who can reach this server controls it")
		return nil, nil
	case config == "":
		return nil, errors.New("set FLOWFORGE_API_TOKENS (name:role:token,...) or FLOWFORGE_AUTH=disabled")
	}
	return auth.Parse(config)
}

// flushTraces sends the last spans before the process ends.
func flushTraces(tracing *telemetry.Tracing, log *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := tracing.Shutdown(ctx); err != nil {
		log.Warn("flush traces", "error", err)
	}
}

// positive reads a whole number greater than zero.
func positive(name string, fallback int) (int, error) {
	n, err := strconv.Atoi(envOr(name, strconv.Itoa(fallback)))
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s must be a positive number", name)
	}
	return n, nil
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
