package gateway

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBreakerLifecycle(t *testing.T) {
	now := time.Unix(0, 0)
	b := &Breaker{Threshold: 3, Cooldown: time.Second, Now: func() time.Time { return now }}
	send := func(success bool) {
		t.Helper()
		if !b.Allow() {
			t.Fatal("refused")
		}
		b.Record(success)
	}
	send(false)
	send(false)
	send(true) // a success resets the count
	send(false)
	send(false)
	send(false)
	if b.Allow() || b.Ready() {
		t.Fatal("should be open")
	}
	now = now.Add(time.Second)
	if !b.Allow() {
		t.Fatal("no trial after the cooldown")
	}
	if b.Allow() {
		t.Fatal("two trials at once")
	}
	b.Record(false) // the trial fails: open again, at once
	if b.Allow() {
		t.Fatal("should be open again")
	}
	now = now.Add(time.Second)
	b.Allow()
	b.Abandon() // a cancelled trial must not wedge the breaker
	send(true)
	for range 5 {
		send(true)
	}
}

func TestBreakerAllowsOneTrialUnderConcurrency(t *testing.T) {
	now := time.Unix(0, 0)
	b := &Breaker{Threshold: 1, Cooldown: time.Second, Now: func() time.Time { return now }}
	b.Allow()
	b.Record(false)
	now = now.Add(time.Minute)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if b.Allow() {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 1 {
		t.Fatal(allowed.Load())
	}
}

func TestRetryBudgetBoundsAmplification(t *testing.T) {
	budget := &RetryBudget{Ratio: 0.1, Burst: 5}
	retries := 0
	for range 1000 { // everything fails, everything wants a retry
		budget.Deposit()
		if budget.Withdraw() {
			retries++
		}
	}
	if retries > 106 || retries < 95 {
		t.Fatalf("%d retries for 1000 requests", retries)
	}
}

// A backend that is "ready" but fails every request is taken out by its breaker.
func TestBreakerRemovesABrokenBackend(t *testing.T) {
	var brokenHits atomic.Int64
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/readyz" {
			brokenHits.Add(1)
			w.WriteHeader(500)
		}
	}))
	t.Cleanup(broken.Close)
	good := backend(t, "good")
	_, g := gatewayOver(t, RoundRobin(), &testBackend{Server: broken}, good)
	failures := 0
	for range 40 {
		if status, _, _ := do(t, "GET", g.URL+"/v1/x", ""); status != 200 {
			failures++
		}
	}
	if brokenHits.Load() != 5 || failures != 5 {
		t.Fatalf("the broken backend got %d requests and caused %d failures", brokenHits.Load(), failures)
	}
}

func TestOverloadIsShed(t *testing.T) {
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/readyz" {
			<-release
		}
	}))
	t.Cleanup(slow.Close)
	first, _ := gatewayOver(t, RoundRobin(), &testBackend{Server: slow})
	limited := httptest.NewServer((&Gateway{Pool: first.Pool, Log: first.Log, MaxInFlight: 2}).Handler())
	t.Cleanup(limited.Close)

	statuses := make(chan int, 6)
	for range 6 {
		go func() {
			res, err := http.Get(limited.URL + "/v1/x")
			if err != nil {
				statuses <- 0
				return
			}
			_ = res.Body.Close()
			statuses <- res.StatusCode
		}()
	}
	next := func() int {
		select {
		case s := <-statuses:
			return s
		case <-time.After(5 * time.Second):
			t.Fatal("excess requests were queued instead of refused")
			return 0
		}
	}
	// Four are refused at once, while two are still waiting.
	for range 4 {
		if s := next(); s != 503 {
			t.Fatal(s)
		}
	}
	if status, _, _ := do(t, "GET", limited.URL+"/healthz", ""); status != 204 {
		t.Fatal("health checks must not be shed")
	}
	close(release)
	for range 2 {
		if s := next(); s != 200 {
			t.Fatal(s)
		}
	}
}
