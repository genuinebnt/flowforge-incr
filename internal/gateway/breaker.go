package gateway

import (
	"sync"
	"time"
)

// Breaker is a circuit breaker for one backend.
//
// Health checks catch a server that is down. A breaker catches one that passes
// its checks and still fails real requests.
//
//	closed ──(threshold failures in a row)──> open
//	open ──(after cooldown)──> half-open: one trial request
//	half-open ──success──> closed      half-open ──failure──> open
//
// While open, requests go elsewhere. That spares callers a long wait and gives
// the backend room to recover. The single trial stops a crowd from rushing back
// the moment the cooldown ends.
type Breaker struct {
	Threshold int
	Cooldown  time.Duration
	Now       func() time.Time

	mu       sync.Mutex
	failures int
	openedAt time.Time // zero while closed
	trying   bool      // a half-open trial is in progress
}

func (b *Breaker) now() time.Time {
	if b.Now != nil {
		return b.Now()
	}
	return time.Now()
}

// Ready reports whether Allow would currently succeed, without taking the
// trial.
func (b *Breaker) Ready() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.openedAt.IsZero() || (!b.trying && b.now().Sub(b.openedAt) >= b.Cooldown)
}

// Allow reports whether a request may be sent. Every true result must be
// followed by exactly one Record or Abandon.
func (b *Breaker) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case b.openedAt.IsZero():
		return true
	case b.trying || b.now().Sub(b.openedAt) < b.Cooldown:
		return false
	}
	b.trying = true
	return true
}

// Record reports how an allowed request went.
func (b *Breaker) Record(success bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if success {
		b.failures, b.openedAt, b.trying = 0, time.Time{}, false
		return
	}
	b.failures++
	if b.trying || b.failures >= max(1, b.Threshold) {
		b.openedAt, b.trying = b.now(), false
	}
}

// Abandon returns an allowed request that told us nothing, such as one the
// client cancelled. Without it a cancelled trial would block all future ones.
func (b *Breaker) Abandon() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.trying = false
}

// RetryBudget limits retries to a share of the traffic.
//
// "Try again" is harmless for one request. In an outage every request fails, and
// retrying them all multiplies the load on whatever is left. With a budget,
// retries may add at most Ratio extra load, plus a small allowance so that a
// quiet system can still retry.
type RetryBudget struct {
	Ratio float64
	Burst float64

	mu     sync.Mutex
	tokens float64
	primed bool
}

func (r *RetryBudget) prime() {
	if !r.primed {
		r.primed, r.tokens = true, r.Burst
	}
}

// Deposit is called once for each original request.
func (r *RetryBudget) Deposit() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.prime()
	r.tokens = min(r.Burst, r.tokens+r.Ratio)
}

// Withdraw is called before a retry, and says whether it may happen.
func (r *RetryBudget) Withdraw() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.prime()
	if r.tokens < 1 {
		return false
	}
	r.tokens--
	return true
}
