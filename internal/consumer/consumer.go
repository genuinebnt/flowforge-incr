// Package consumer processes events from a broker that delivers each one at
// least once.
//
// "Exactly once" is not something delivery can provide. What can be provided is
// that processing twice has the same effect as once.
package consumer

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"log/slog"

	"flowforge/internal/event"
)

// Outcome tells the caller what to do with the message.
type Outcome int

// Ack removes the message. Retry asks for it to be delivered again.
const (
	Retry Outcome = iota
	Ack
)

// Tx is a database transaction in which an effect is applied.
type Tx interface {
	Exec(ctx context.Context, sql string, args ...any) error
}

// Inbox is a consumer's durable memory.
type Inbox interface {
	// Once runs apply in a transaction that also records eventID as processed.
	// If it already was, apply is not run and duplicate is true.
	Once(ctx context.Context, consumer, eventID string, apply func(context.Context, Tx) error) (duplicate bool, err error)
	// Failed counts a failure and returns how many there have been.
	Failed(ctx context.Context, consumer, eventID string) (int, error)
	// DeadLetter sets a message aside. It is safe to repeat.
	DeadLetter(ctx context.Context, consumer, eventID string, payload []byte, reason string) error
}

// Handler is the business part of a consumer. Its effect must be made through
// tx, or it is not covered by the duplicate check. An effect elsewhere, such as
// an email, needs its own idempotency key: the event id is a good one.
type Handler func(ctx context.Context, tx Tx, e event.Event) error

// Processor applies the delivery rules to one message at a time.
type Processor struct {
	// Name separates this consumer's memory from others'.
	Name   string
	Inbox  Inbox
	Handle Handler
	// MaxAttempts is how many failures a message may have before it is set
	// aside. Zero means 5.
	MaxAttempts int
	Log         *slog.Logger
}

// Process handles one delivery. fallbackID identifies a message too broken to
// yield an event id.
func (p *Processor) Process(ctx context.Context, fallbackID string, payload []byte) Outcome {
	var e event.Event
	err := json.Unmarshal(payload, &e)
	switch {
	case err != nil:
		return p.deadLetter(ctx, fallbackID, payload, "not a valid event: "+err.Error())
	case e.ExecutionID == "" || e.Seq < 1:
		return p.deadLetter(ctx, fallbackID, payload, "the event has no identity")
	case e.Version != event.SchemaVersion:
		// A newer producer. Guessing at its meaning could do damage.
		return p.deadLetter(ctx, fallbackID, payload, fmt.Sprintf("unknown event version %d", e.Version))
	}
	// These three can never succeed, so retrying them is pointless. Everything
	// below may be temporary.

	id := fmt.Sprintf("%s/%d", e.ExecutionID, e.Seq)
	duplicate, err := p.Inbox.Once(ctx, p.Name, id, func(ctx context.Context, tx Tx) error {
		return p.Handle(ctx, tx, e)
	})
	switch {
	case err == nil:
		if duplicate {
			p.Log.Debug("duplicate ignored", "event_id", id)
		}
		return Ack
	case ctx.Err() != nil:
		return Retry // we are stopping; this is not the message's fault
	}

	// The count is kept here, in the database, rather than trusting the
	// broker's delivery count, which not every setup provides.
	attempts, countErr := p.Inbox.Failed(ctx, p.Name, id)
	if countErr != nil {
		p.Log.Error("count failure", "event_id", id, "error", countErr)
		return Retry
	}
	limit := p.MaxAttempts
	if limit <= 0 {
		limit = 5
	}
	p.Log.Warn("handling failed", "event_id", id, "attempt", attempts, "error", err)
	if attempts >= limit {
		return p.deadLetter(ctx, id, payload, err.Error())
	}
	return Retry
}

func (p *Processor) deadLetter(ctx context.Context, id string, payload []byte, reason string) Outcome {
	if err := p.Inbox.DeadLetter(ctx, p.Name, id, payload, reason); err != nil {
		p.Log.Error("dead-letter failed", "event_id", id, "error", err)
		return Retry // never drop a message we could not set aside
	}
	p.Log.Error("message dead-lettered", "event_id", id, "reason", reason)
	return Ack
}

// Audit records every event.
func Audit(ctx context.Context, tx Tx, e event.Event) error {
	return tx.Exec(ctx, `
		INSERT INTO audit_log (execution_id, seq, type, task_id, detail, occurred_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		e.ExecutionID, e.Seq, string(e.Type), e.TaskID, e.Detail, e.At)
}
