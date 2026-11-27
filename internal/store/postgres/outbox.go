package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"flowforge/internal/outbox"
)

var _ outbox.Source = (*Store)(nil)

// relayLock lets only one relay publish at a time.
const relayLock = migrationLock + 1

// WithPending implements outbox.Source.
//
// It selects rows that are not yet published, not rows above the last id seen.
// Identity values are assigned before commit, so id 7 can become visible after
// id 8. A "greater than 8" cursor would skip 7 for ever.
//
// Within one execution, ids and sequence numbers do agree, because writers of
// an execution queue on its row lock (step 30).
//
// The transaction stays open while publishing. That is acceptable for a short
// batch with one relay. A busier system would claim rows with a lease instead.
func (s *Store) WithPending(ctx context.Context, limit int, publish func([]outbox.Message) (int, error)) (int, error) {
	var sent int
	var publishErr error
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var leader bool
		if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, relayLock).Scan(&leader); err != nil {
			return err
		}
		if !leader {
			return nil
		}
		rows, err := tx.Query(ctx, `
			SELECT id, payload FROM outbox WHERE published_at IS NULL ORDER BY id LIMIT $1`, limit)
		if err != nil {
			return err
		}
		messages, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (m outbox.Message, err error) {
			err = row.Scan(&m.ID, &m.Event) // pgx decodes the jsonb column
			return m, err
		})
		if err != nil || len(messages) == 0 {
			return err
		}
		sent, publishErr = publish(messages)
		ids := make([]int64, sent)
		for i := range ids {
			ids[i] = messages[i].ID
		}
		// Mark what did get through, even if a later one failed.
		_, err = tx.Exec(ctx, `UPDATE outbox SET published_at = clock_timestamp() WHERE id = ANY($1)`, ids)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("relay outbox: %w", err)
	}
	return sent, publishErr
}

// OutboxBacklog reports how many messages wait and how old the oldest is.
func (s *Store) OutboxBacklog(ctx context.Context) (count int, oldest time.Duration, err error) {
	var seconds float64
	err = s.pool.QueryRow(ctx, `
		SELECT count(*), coalesce(extract(epoch FROM clock_timestamp() - min(created_at)), 0)::float8
		FROM outbox WHERE published_at IS NULL`).Scan(&count, &seconds)
	return count, time.Duration(seconds * float64(time.Second)), err
}
