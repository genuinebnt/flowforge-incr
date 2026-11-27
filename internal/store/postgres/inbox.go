package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"flowforge/internal/consumer"
)

var _ consumer.Inbox = (*Store)(nil)

type inboxTx struct{ tx pgx.Tx }

func (t inboxTx) Exec(ctx context.Context, sql string, args ...any) error {
	_, err := t.tx.Exec(ctx, sql, args...)
	return err
}

// Once implements consumer.Inbox.
//
// Claiming the id comes first. A concurrent delivery of the same event then
// blocks on the unique index until this transaction ends: if it commits, the
// other sees a duplicate; if it rolls back, the other gets its turn. "Check,
// then insert" would let both through.
func (s *Store) Once(ctx context.Context, name, eventID string, apply func(context.Context, consumer.Tx) error) (duplicate bool, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`INSERT INTO inbox (consumer, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, name, eventID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			duplicate = true
			return nil
		}
		return apply(ctx, inboxTx{tx})
	})
	if err != nil {
		return false, fmt.Errorf("process %s: %w", eventID, err)
	}
	return duplicate, nil
}

// Failed implements consumer.Inbox. It runs outside the failed transaction, or
// the count would be rolled back with it.
func (s *Store) Failed(ctx context.Context, name, eventID string) (attempts int, err error) {
	err = s.pool.QueryRow(ctx, `
		INSERT INTO consumer_failures (consumer, event_id, attempts) VALUES ($1, $2, 1)
		ON CONFLICT (consumer, event_id) DO UPDATE SET attempts = consumer_failures.attempts + 1
		RETURNING attempts`, name, eventID).Scan(&attempts)
	return attempts, err
}

// DeadLetter implements consumer.Inbox.
func (s *Store) DeadLetter(ctx context.Context, name, eventID string, payload []byte, reason string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO dead_letters (consumer, event_id, payload, reason) VALUES ($1, $2, $3, $4)
		ON CONFLICT (consumer, event_id) DO NOTHING`, name, eventID, payload, reason)
	return err
}
