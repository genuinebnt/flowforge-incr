// Package scheduler decides which executions this process works on.
package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"flowforge/internal/engine"
)

// Work is an unfinished execution.
type Work struct {
	ID              string
	CancelRequested bool
}

// Dispatcher keeps unfinished executions moving. It repeatedly asks which exist
// and starts the ones it is not already running, up to a limit.
//
// It holds no durable state. The database is the queue, so a restarted process
// finds its work again without any special recovery path. Several processes may
// run dispatchers against one database: claiming (step 09) keeps each
// execution with one owner.
type Dispatcher struct {
	// Unfinished returns the executions that still need work, oldest first.
	Unfinished func(ctx context.Context) ([]Work, error)
	// Execute runs one execution to completion.
	Execute func(ctx context.Context, id string) (engine.Status, error)

	// MaxConcurrent bounds the executions running at once. It must be positive.
	MaxConcurrent int
	// PollInterval is how often to look for work when nothing wakes us.
	PollInterval time.Duration
	// RetryDelay is how long to leave an execution alone after an error, so a
	// persistent fault does not become a busy loop.
	RetryDelay time.Duration
	Log        *slog.Logger

	// Drain, once closed, stops new executions from starting. Run returns when
	// the ones in progress have returned.
	Drain <-chan struct{}

	once sync.Once
	wake chan struct{}
}

func (d *Dispatcher) wakeChannel() chan struct{} {
	// A buffer of one: many wake-ups while busy collapse into one more pass.
	d.once.Do(func() { d.wake = make(chan struct{}, 1) })
	return d.wake
}

// Wake asks for a pass soon, for example right after an execution is created.
// It never blocks. Polling remains the guarantee; waking only reduces delay.
//
// Port note: compare tokio's Notify.
func (d *Dispatcher) Wake() {
	select {
	case d.wakeChannel() <- struct{}{}:
	default: // a wake-up is already pending
	}
}

// Run dispatches until ctx is cancelled, then waits for every execution it
// started to stop. Cancelling interrupts them; they stay resumable.
func (d *Dispatcher) Run(ctx context.Context) {
	var wg sync.WaitGroup
	defer wg.Wait()

	// running and notBefore belong to this goroutine alone. Workers report back
	// over a channel instead of locking and editing the maps themselves.
	// Each running execution can be cancelled on its own, with a cause that
	// says why.
	running := map[string]context.CancelCauseFunc{}
	notBefore := map[string]time.Time{}
	type finished struct {
		id  string
		err error
	}
	results := make(chan finished, d.MaxConcurrent)

	ticker := time.NewTicker(d.PollInterval)
	defer ticker.Stop()

	draining, drain := false, d.Drain
	for ctx.Err() == nil && !(draining && len(running) == 0) {
		work, err := d.Unfinished(ctx)
		if err != nil && ctx.Err() == nil {
			d.Log.Error("list unfinished executions", "error", err)
		}
		for _, w := range work {
			if cancel, ours := running[w.ID]; ours {
				// The request may have arrived through another server. Reading it
				// from the database reaches us wherever it was made.
				if w.CancelRequested {
					cancel(engine.ErrCancelRequested)
				}
				continue
			}
			if draining || len(running) >= d.MaxConcurrent {
				continue // the rest wait their turn: this is backpressure
			}
			if time.Now().Before(notBefore[w.ID]) {
				continue
			}
			delete(notBefore, w.ID)
			executionCtx, cancel := context.WithCancelCause(ctx)
			running[w.ID] = cancel
			wg.Go(func() {
				_, err := d.Execute(executionCtx, w.ID)
				results <- finished{w.ID, err} // never blocks: see the buffer size
			})
		}

		select {
		case <-ctx.Done():
		case <-drain:
			draining, drain = true, nil
		case <-ticker.C:
		case <-d.wakeChannel():
		case f := <-results:
			running[f.id](nil) // releases the context's resources
			delete(running, f.id)
			switch {
			case f.err == nil, errors.Is(f.err, engine.ErrInterrupted), errors.Is(f.err, engine.ErrParked):
			case errors.Is(f.err, engine.ErrBusy):
				notBefore[f.id] = time.Now().Add(d.RetryDelay) // someone else has it
			default:
				d.Log.Error("execution stopped", "execution_id", f.id, "error", f.err)
				notBefore[f.id] = time.Now().Add(d.RetryDelay)
			}
		}
	}
}
