package engine

import (
	"math/rand/v2"
	"time"

	"flowforge/internal/workflow"
)

const (
	// DefaultBackoff is the first retry delay of a task that sets none.
	DefaultBackoff = 500 * time.Millisecond
	// MaxBackoff caps the doubling.
	MaxBackoff = 5 * time.Minute
)

// Backoff is the delay before the retry that follows the given attempt
// (counting from 1), before jitter. It doubles each time, up to MaxBackoff.
//
// Doubling gives a struggling dependency room to recover. The cap keeps the
// wait useful. The loop, not a shift, avoids overflow for large attempts.
func Backoff(task workflow.Task, attempt int) time.Duration {
	d := task.Backoff()
	if d == 0 {
		d = DefaultBackoff
	}
	for i := 1; i < attempt && d < MaxBackoff; i++ {
		d *= 2
	}
	return min(d, MaxBackoff)
}

// halfJitter picks a delay between half of d and d.
//
// Without jitter, everything that failed together retries together, and hits
// the recovering dependency in waves. Keeping at least half preserves the
// growth of the backoff.
func halfJitter(d time.Duration) time.Duration {
	half := d / 2
	return half + rand.N(d-half+1)
}
