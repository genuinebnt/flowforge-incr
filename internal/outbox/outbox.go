// Package outbox publishes stored messages to other services.
//
// # The problem
//
// A service must change its database and tell others about it. Done as two
// separate steps, a crash between them loses the message (publish after commit)
// or announces something that never happened (publish before commit). No
// ordering of the two fixes it.
//
// # The pattern
//
// Write the message into a table in the same transaction as the change. A relay
// then publishes from that table. A crash after publishing but before marking
// the row means the message is sent again.
//
// So delivery is at least once, never exactly once. Consumers must recognise
// duplicates (step 34).
package outbox

import (
	"context"
	"log/slog"
	"time"

	"flowforge/internal/event"
)

// Publisher delivers one event. When it returns nil the destination has
// durably accepted it.
//
// Events of one execution are passed in sequence order, and a publisher must
// keep them in that order.
type Publisher interface {
	Publish(ctx context.Context, e event.Event) error
}

// Message is a pending outbox row.
type Message struct {
	ID    int64
	Event event.Event
}

// Source is the stored outbox.
type Source interface {
	// WithPending calls publish with up to limit unpublished messages, oldest
	// first, while holding the right to relay, which at most one caller has at a
	// time. publish returns how many it delivered from the front of the slice,
	// and those are marked published. It returns how many that was.
	WithPending(ctx context.Context, limit int, publish func([]Message) (int, error)) (int, error)
}

// Relay moves messages from a Source to a Publisher.
//
// Only one relay is active at a time, even with many servers. That keeps each
// execution's events in order, at the price of throughput. The others stand by,
// and one takes over if the active one dies.
type Relay struct {
	Source    Source
	Publisher Publisher
	// BatchSize and Interval tune the relay. Zero means defaults.
	BatchSize int
	Interval  time.Duration
	Log       *slog.Logger
}

const (
	defaultBatch    = 100
	defaultInterval = 200 * time.Millisecond
	maxPause        = 30 * time.Second
)

// Run relays until ctx is cancelled.
func (r *Relay) Run(ctx context.Context) {
	batch, interval := r.BatchSize, r.Interval
	if batch <= 0 {
		batch = defaultBatch
	}
	if interval <= 0 {
		interval = defaultInterval
	}
	pause := interval
	for ctx.Err() == nil {
		sent, err := r.Source.WithPending(ctx, batch, func(messages []Message) (int, error) {
			for i, m := range messages {
				// Stop at the first failure. Carrying on would deliver later
				// events of this execution before this one.
				//
				// The cost: one message that can never be published blocks all
				// those behind it. Watch the age of the oldest one (step 43).
				if err := r.Publisher.Publish(ctx, m.Event); err != nil {
					return i, err
				}
			}
			return len(messages), nil
		})
		switch {
		case err != nil && ctx.Err() == nil:
			// Back off, so an outage does not become a flood of retries.
			r.Log.Warn("publish failed; will retry", "published", sent, "retry_in", pause.String(), "error", err)
			if !sleep(ctx, pause) {
				return
			}
			pause = min(2*pause, maxPause)
			continue
		case sent == batch:
			pause = interval
			continue // there is probably more
		}
		pause = interval
		if !sleep(ctx, interval) {
			return
		}
	}
}

func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-time.After(d):
		return true
	case <-ctx.Done():
		return false
	}
}
