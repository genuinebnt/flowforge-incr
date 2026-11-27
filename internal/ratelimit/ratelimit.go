// Package ratelimit limits how often something may happen, per key.
package ratelimit

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Limiter is a set of token buckets, one per key.
//
// The token bucket: a bucket holds at most `burst` tokens and gains `rate` of
// them per second. Each request takes one. So a caller may send `burst`
// requests at once after being quiet, but over time cannot exceed `rate`.
//
// Nothing refills on a timer. Each bucket remembers when it was last touched,
// and the tokens earned since then are computed when it is next used. That
// costs nothing for idle keys.
//
// This limiter lives in one process. With N servers a caller gets N times the
// limit. The postgres package has a shared one.
type Limiter struct {
	rate  float64 // tokens per second
	burst float64
	// now is the clock. Injecting it lets tests move time instead of sleeping.
	now func() time.Time

	mu      sync.Mutex
	buckets map[string]*bucket
	swept   time.Time
}

type bucket struct {
	tokens float64
	at     time.Time // when tokens was last computed
}

// New returns a limiter allowing rate requests per second with bursts of up to
// burst. A nil now means the real clock.
func New(rate float64, burst int, now func() time.Time) *Limiter {
	if now == nil {
		now = time.Now
	}
	return &Limiter{rate: rate, burst: float64(burst), now: now, buckets: map[string]*bucket{}, swept: now()}
}

// Parse reads "rate:burst", for example "20:40".
func Parse(config string) (*Limiter, error) {
	left, right, ok := strings.Cut(config, ":")
	rate, rateErr := strconv.ParseFloat(left, 64)
	burst, burstErr := strconv.Atoi(right)
	if !ok || rateErr != nil || burstErr != nil || !(rate > 0) || math.IsInf(rate, 0) || burst < 1 {
		return nil, fmt.Errorf("rate limit %q: want rate:burst, both positive", config)
	}
	return New(rate, burst, nil), nil
}

// Settings returns the rate and burst.
func (l *Limiter) Settings() (rate float64, burst int) { return l.rate, int(l.burst) }

// Allow takes one token for key. If none is left, ok is false and retryAfter
// says how long until one will be.
func (l *Limiter) Allow(key string) (ok bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.refill(key)
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, l.wait(b)
}

// Exhausted reports whether key has no token left, without taking one.
func (l *Limiter) Exhausted(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if b := l.refill(key); b.tokens < 1 {
		return true, l.wait(b)
	}
	return false, 0
}

func (l *Limiter) wait(b *bucket) time.Duration {
	return time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
}

// refill brings a bucket up to date. The caller must hold the lock.
func (l *Limiter) refill(key string) *bucket {
	now := l.now()
	l.sweep(now)
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, at: now}
		l.buckets[key] = b
		return b
	}
	b.tokens = min(l.burst, b.tokens+now.Sub(b.at).Seconds()*l.rate)
	b.at = now
	return b
}

// sweep forgets buckets that have refilled completely. A full bucket behaves
// exactly like a new one, so dropping it changes nothing. Without this, a
// stream of new keys (for example, addresses) would grow the map for ever.
func (l *Limiter) sweep(now time.Time) {
	full := time.Duration(l.burst / l.rate * float64(time.Second))
	if now.Sub(l.swept) < max(full, time.Minute) {
		return
	}
	l.swept = now
	for key, b := range l.buckets {
		if now.Sub(b.at) >= full {
			delete(l.buckets, key)
		}
	}
}

// Local adapts a Limiter to callers that also work with shared limiters, which
// need a context and can fail.
type Local struct{ *Limiter }

// Allow takes one token for key. It never returns an error.
func (l Local) Allow(_ context.Context, key string) (bool, time.Duration, error) {
	ok, retryAfter := l.Limiter.Allow(key)
	return ok, retryAfter, nil
}
