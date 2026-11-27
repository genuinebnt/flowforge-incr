package postgres

import (
	"context"
	"fmt"
	"time"
)

// RateLimiter is the token bucket of step 18 kept in the database, so that all
// servers share one bucket per caller. With a limiter in each server, N servers
// allow N times the limit, and the figure changes whenever you scale.
//
// The price is a database round trip, and a row write, for every request. That
// is fine at this size. At a high rate, the usual answers are a faster store
// such as Redis, or giving each server a share of the limit to spend locally.
type RateLimiter struct {
	store *Store
	rate  float64
	burst float64
}

// RateLimiter returns a shared limiter of rate per second with the given burst.
func (s *Store) RateLimiter(rate float64, burst int) *RateLimiter {
	return &RateLimiter{s, rate, float64(burst)}
}

// Allow takes one token for key.
//
// Refill, check and take happen in ONE statement. The upsert locks the row, so
// concurrent requests queue and each sees what the one before it left. Reading
// in one statement and writing in another would let two servers spend the same
// token.
//
// The database's clock measures time, so servers whose clocks differ cannot
// create tokens.
func (l *RateLimiter) Allow(ctx context.Context, key string) (bool, time.Duration, error) {
	var allowed bool
	var tokens float64
	err := l.store.pool.QueryRow(ctx, `
		INSERT INTO rate_buckets AS b (key, tokens, allowed, updated_at)
		VALUES ($1, $3::float8 - 1, true, clock_timestamp())
		ON CONFLICT (key) DO UPDATE SET (tokens, allowed, updated_at) = (
			SELECT CASE WHEN full_now >= 1 THEN full_now - 1 ELSE full_now END, full_now >= 1, now_is
			FROM (
				SELECT least($3::float8,
					b.tokens + greatest(0, extract(epoch FROM t.now_is - b.updated_at)::float8) * $2::float8
				) AS full_now, t.now_is
				FROM (SELECT clock_timestamp() AS now_is) AS t
			) AS refilled
		)
		RETURNING allowed, tokens`, key, l.rate, l.burst).Scan(&allowed, &tokens)
	if err != nil {
		return false, 0, fmt.Errorf("rate limit: %w", err)
	}
	if allowed {
		return true, 0, nil
	}
	return false, time.Duration((1 - tokens) / l.rate * float64(time.Second)), nil
}

// SweepRateBuckets removes buckets that have been idle long enough to be full
// again, which makes them equivalent to missing ones.
func (s *Store) SweepRateBuckets(ctx context.Context, idle time.Duration) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM rate_buckets WHERE updated_at < clock_timestamp() - $1 * interval '1 millisecond'`,
		idle.Milliseconds())
	return err
}
