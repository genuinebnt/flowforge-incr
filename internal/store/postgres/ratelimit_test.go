package postgres_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"flowforge/internal/pgtest"
	"flowforge/internal/store/postgres"
)

// Three "servers" hammer one key at once. Together they get exactly the burst.
func TestSharedLimitHoldsAcrossServers(t *testing.T) {
	url := pgtest.Schema(t)
	stores := []*postgres.Store{open(t, url), open(t, url), open(t, url)}
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for i := range 150 {
		limiter := stores[i%3].RateLimiter(0.001, 20) // refill is negligible here
		wg.Go(func() {
			ok, _, err := limiter.Allow(context.Background(), "alice")
			if err != nil {
				t.Error(err)
			}
			if ok {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 20 {
		t.Fatalf("allowed %d, want 20", allowed.Load())
	}
}

func TestSharedLimitRefills(t *testing.T) {
	s := open(t, pgtest.Schema(t))
	l := s.RateLimiter(10, 2)
	take := func(key string) (bool, time.Duration) {
		t.Helper()
		ok, wait, err := l.Allow(t.Context(), key)
		if err != nil {
			t.Fatal(err)
		}
		return ok, wait
	}
	take("a")
	take("a")
	ok, wait := take("a")
	if ok || wait <= 0 || wait > 100*time.Millisecond {
		t.Fatalf("%v %v", ok, wait)
	}
	if other, _ := take("b"); !other {
		t.Fatal("keys share a bucket")
	}
	// Refused requests must not push the next token further away.
	for range 20 {
		take("a")
	}
	time.Sleep(150 * time.Millisecond)
	if ok, _ := take("a"); !ok {
		t.Fatal("did not refill")
	}
	if err := s.SweepRateBuckets(t.Context(), 0); err != nil {
		t.Fatal(err)
	}
}
