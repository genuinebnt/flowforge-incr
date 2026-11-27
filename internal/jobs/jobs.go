// Package jobs hands tasks to workers that may be slow, may crash and may
// vanish from the network.
//
// # Leases
//
// A worker does not own a job. It borrows it for a limited time and keeps it by
// sending heartbeats. If they stop, the lease runs out and another worker may
// take the job. No one has to detect the failure: silence is enough.
//
// # Fencing
//
// A lease alone is not safe. A worker can stall (a long pause, a lost network),
// lose its lease without knowing, and then report a result after another worker
// has taken over. So each lease carries a token that only ever increases, and
// every write must present the latest one. The stale worker is refused.
//
// Fencing protects this system's state. It cannot take back what the stale
// worker did elsewhere. The task still runs at least once, and sometimes twice
// at the same time.
//
// # Why not the session lock of step 09?
//
// There, the owner held a database connection, so losing the lock and losing
// the ability to write were the same event. A worker across a network has no
// such connection, so time and tokens have to stand in for it.
package jobs

import (
	"context"
	"errors"
	"time"

	"flowforge/internal/engine"
)

var (
	// ErrNoWork means no job is available right now.
	ErrNoWork = errors.New("no job available")
	// ErrLeaseLost means the caller no longer holds the job: it was taken over,
	// cancelled or already finished. The caller must stop working on it.
	ErrLeaseLost = errors.New("lease lost")
)

// MaxDeliveries is how often a job may be leased. One that keeps losing its
// worker, perhaps because it crashes them, is failed instead of taking down
// workers for ever.
const MaxDeliveries = 5

// Lease is the right to work on one job for a while.
type Lease struct {
	JobID string
	Token int64
	Job   engine.Job
	// TTL is how long the lease lasts without a heartbeat. It is a duration,
	// not a deadline, so the worker's clock need not match the database's.
	TTL time.Duration
}

// Source is a worker's view of the queue.
type Source interface {
	// Lease takes the oldest available job, or returns ErrNoWork.
	Lease(ctx context.Context, worker string, ttl time.Duration) (Lease, error)
	// Heartbeat extends a lease. It returns ErrLeaseLost if it is not held.
	Heartbeat(ctx context.Context, jobID string, token int64, ttl time.Duration) error
	// Complete records the result. An empty failure means success.
	Complete(ctx context.Context, jobID string, token int64, failure string) error
}

// Result is the state of a job as its creator sees it.
type Result struct {
	Done    bool
	Failure string
}

// Queue is the scheduler's view.
type Queue interface {
	// Enqueue adds a job and returns its id. Earlier unfinished attempts at the
	// same task are cancelled, which revokes their leases.
	Enqueue(ctx context.Context, job engine.Job) (string, error)
	Result(ctx context.Context, jobID string) (Result, error)
	CancelJob(ctx context.Context, jobID string) error
}

// Runner is an engine.Runner that has workers do the job. The engine cannot
// tell it from a local one.
type Runner struct {
	Queue Queue
	// Poll is how often to look for the result. Zero means 100 ms.
	Poll time.Duration
}

const cancelTimeout = 5 * time.Second

// Run implements engine.Runner. If ctx ends first, the job is cancelled, and
// its worker finds out at its next heartbeat.
//
// A task timeout therefore includes the time spent waiting for a worker.
func (r *Runner) Run(ctx context.Context, job engine.Job) error {
	id, err := r.Queue.Enqueue(ctx, job)
	if err != nil {
		return err
	}
	ticker := time.NewTicker(orDefault(r.Poll, 100*time.Millisecond))
	defer ticker.Stop()
	for {
		result, err := r.Queue.Result(ctx, id)
		switch {
		case err == nil && result.Done && result.Failure != "":
			return errors.New(result.Failure)
		case err == nil && result.Done:
			return nil
		}
		// A failed look is not a failed task. Keep asking until ctx ends.
		select {
		case <-ticker.C:
		case <-ctx.Done():
			cancel, done := context.WithTimeout(context.WithoutCancel(ctx), cancelTimeout)
			defer done()
			_ = r.Queue.CancelJob(cancel, id) // if this fails, the lease still expires
			return ctx.Err()
		}
	}
}

func orDefault(d, fallback time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return fallback
}
