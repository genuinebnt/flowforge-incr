package ratelimit

import (
	"math/rand/v2"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func TestBurstThenSteadyRate(t *testing.T) {
	c := &clock{time.Unix(0, 0)}
	l := New(10, 3, c.now)
	for i := range 3 {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("burst request %d refused", i)
		}
	}
	ok, wait := l.Allow("a")
	if ok || wait != 100*time.Millisecond {
		t.Fatalf("ok %v wait %v", ok, wait)
	}
	if other, _ := l.Allow("b"); !other {
		t.Fatal("keys must not share a bucket")
	}
	c.advance(wait)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("waiting exactly retryAfter must be enough")
	}
	c.advance(time.Hour)
	allowed := 0
	for range 10 {
		if ok, _ := l.Allow("a"); ok {
			allowed++
		}
	}
	if allowed != 3 {
		t.Fatalf("idle time must not bank more than the burst: %d", allowed)
	}
}

// Invariant, for any pattern of arrivals: in a window of length T, at most
// burst + rate*T requests are allowed.
func TestNeverExceedsTheBound(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1))
	for range 200 {
		rate, burst := 1+r.Float64()*50, 1+r.IntN(20)
		c := &clock{time.Unix(0, 0)}
		l := New(rate, burst, c.now)
		allowed := 0
		for range 500 {
			c.advance(time.Duration(r.IntN(50)) * time.Millisecond)
			if ok, _ := l.Allow("k"); ok {
				allowed++
			}
			bound := float64(burst) + rate*c.t.Sub(time.Unix(0, 0)).Seconds()
			if float64(allowed) > bound+1e-6 {
				t.Fatalf("rate %v burst %d: %d allowed, bound %v", rate, burst, allowed, bound)
			}
		}
	}
}

func TestConcurrentCallersShareExactlyTheBurst(t *testing.T) {
	c := &clock{time.Unix(0, 0)}
	l := New(1, 100, c.now)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 500 {
		wg.Go(func() {
			if ok, _ := l.Allow("k"); ok {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 100 {
		t.Fatalf("allowed %d", allowed.Load())
	}
}

func TestIdleBucketsAreForgotten(t *testing.T) {
	c := &clock{time.Unix(0, 0)}
	l := New(10, 5, c.now)
	for i := range 1000 {
		l.Allow(strconv.Itoa(i))
	}
	c.advance(2 * time.Minute)
	l.Allow("new")
	if len(l.buckets) != 1 {
		t.Fatalf("%d buckets", len(l.buckets))
	}
}

func TestParse(t *testing.T) {
	for _, bad := range []string{"", "10", "0:1", "-1:1", "1:0", "x:1", "NaN:1", "Inf:1"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
