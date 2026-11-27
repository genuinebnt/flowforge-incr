package jobs

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"flowforge/internal/engine"
)

// DefaultTTL is how long a lease lasts without a heartbeat. Shorter means a
// dead worker is noticed sooner, and a slow one is more often written off.
const DefaultTTL = 15 * time.Second

// Worker takes jobs from a Source and runs them.
type Worker struct {
	Name   string
	Source Source
	Runner engine.Runner
	// Concurrency is how many jobs run at once. Zero means 1.
	Concurrency int
	// TTL is the lease length, Idle how long to wait when there is no work.
	TTL, Idle time.Duration
	// Drain, once closed, stops new leases. Run returns when running jobs end.
	Drain <-chan struct{}
	Log   *slog.Logger
}

// Run works until drained or until ctx is cancelled. Cancelling abandons the
// running jobs; their leases expire and others take them over.
func (w *Worker) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for range max(1, w.Concurrency) {
		wg.Go(func() { w.loop(ctx) })
	}
	wg.Wait()
}

func (w *Worker) loop(ctx context.Context) {
	ttl := orDefault(w.TTL, DefaultTTL)
	idle := orDefault(w.Idle, 200*time.Millisecond)
	for ctx.Err() == nil {
		select {
		case <-w.Drain:
			return
		default:
		}
		// Pulling work only when free is the worker's backpressure: nothing is
		// pushed at a busy one.
		lease, err := w.Source.Lease(ctx, w.Name, ttl)
		if err != nil {
			if !errors.Is(err, ErrNoWork) && ctx.Err() == nil {
				w.Log.Warn("lease failed", "error", err)
			}
			select {
			case <-time.After(idle):
			case <-w.Drain:
			case <-ctx.Done():
			}
			continue
		}
		w.work(ctx, lease)
	}
}

// work runs one leased job while keeping its lease alive.
func (w *Worker) work(ctx context.Context, lease Lease) {
	log := w.Log.With("job", lease.JobID, "token", lease.Token)
	jobCtx, abandon := context.WithCancelCause(ctx)
	defer abandon(nil)

	// Three heartbeats per lease: one or two may be lost without harm.
	interval := lease.TTL / 3
	beating := make(chan struct{})
	go func() {
		defer close(beating)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		lastOK := time.Now()
		for {
			select {
			case <-jobCtx.Done():
				return
			case <-ticker.C:
			}
			call, cancel := context.WithTimeout(jobCtx, interval)
			err := w.Source.Heartbeat(call, lease.JobID, lease.Token, lease.TTL)
			cancel()
			switch {
			case err == nil:
				lastOK = time.Now()
			case errors.Is(err, ErrLeaseLost):
				abandon(ErrLeaseLost)
				return
			case time.Since(lastOK) > lease.TTL:
				// We cannot reach the queue and the lease has surely run out.
				// Assume the worst and stop: someone else may be running this.
				abandon(ErrLeaseLost)
				return
			}
		}
	}()

	err := w.Runner.Run(jobCtx, lease.Job)
	lost := errors.Is(context.Cause(jobCtx), ErrLeaseLost)
	abandon(nil)
	<-beating

	switch {
	case lost:
		log.Info("job abandoned: the lease was lost")
		return
	case ctx.Err() != nil:
		return // stopping: let the lease expire so another worker redoes it
	}
	failure := ""
	if err != nil {
		failure = err.Error()
	}
	w.report(ctx, log, lease, failure)
}

// report records the result, retrying while the lease could still be ours.
// Giving up early would throw away finished work.
func (w *Worker) report(ctx context.Context, log *slog.Logger, lease Lease, failure string) {
	deadline := time.Now().Add(lease.TTL)
	for {
		call, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		err := w.Source.Complete(call, lease.JobID, lease.Token, failure)
		cancel()
		switch {
		case err == nil:
			return
		case errors.Is(err, ErrLeaseLost):
			log.Info("result refused: the lease was lost")
			return
		case time.Now().After(deadline):
			log.Error("could not report the result", "error", err)
			return
		}
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return
		}
	}
}
