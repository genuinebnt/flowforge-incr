// Package gateway is the single front door: it spreads requests over several
// API servers and hides which ones are healthy.
//
// It does not authenticate or know what the API means. Each server still checks
// every request, so a request that somehow bypasses the gateway gains nothing.
package gateway

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// Backend is one API server.
type Backend struct {
	URL      *url.URL
	breaker  Breaker
	healthy  atomic.Bool
	inflight atomic.Int64
}

// Healthy reports what the last health check found.
func (b *Backend) Healthy() bool { return b.healthy.Load() }

// Strategy chooses a backend among usable ones. candidates is never empty.
type Strategy func(candidates []*Backend) *Backend

// RoundRobin takes turns. It is fair when requests cost about the same.
func RoundRobin() Strategy {
	var turn atomic.Uint64
	return func(c []*Backend) *Backend { return c[(turn.Add(1)-1)%uint64(len(c))] }
}

// LeastConnections picks the backend with the fewest requests in progress. It
// adapts when costs differ, such as long event streams beside quick reads. Ties
// take turns, or an idle system would send everything to the first.
func LeastConnections() Strategy {
	tie := RoundRobin()
	return func(c []*Backend) *Backend {
		least := c[0].inflight.Load()
		for _, b := range c[1:] {
			least = min(least, b.inflight.Load())
		}
		var best []*Backend
		for _, b := range c {
			if b.inflight.Load() <= least {
				best = append(best, b)
			}
		}
		if len(best) == 0 { // counts moved under us
			return tie(c)
		}
		return tie(best)
	}
}

// StrategyByName looks a strategy up.
func StrategyByName(name string) (Strategy, error) {
	switch name {
	case "round-robin":
		return RoundRobin(), nil
	case "least-connections":
		return LeastConnections(), nil
	}
	return nil, fmt.Errorf("unknown balancing strategy %q", name)
}

// Pool is the set of backends and their health.
type Pool struct {
	backends []*Backend
	choose   Strategy
}

// NewPool parses the backend URLs. They start unhealthy: nothing is sent
// anywhere that has not answered.
func NewPool(urls []string, choose Strategy) (*Pool, error) {
	p := &Pool{choose: choose}
	for _, raw := range urls {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("invalid backend URL %q", raw)
		}
		p.backends = append(p.backends, &Backend{URL: u,
			breaker: Breaker{Threshold: 5, Cooldown: 5 * time.Second}})
	}
	if len(p.backends) == 0 {
		return nil, fmt.Errorf("no backends")
	}
	return p, nil
}

// Pick chooses a healthy backend that is not in tried and passes usable. It
// returns nil if there is none.
func (p *Pool) Pick(tried []*Backend, usable func(*Backend) bool) *Backend {
	var candidates []*Backend
	for _, b := range p.backends {
		if b.Healthy() && !slices.Contains(tried, b) && (usable == nil || usable(b)) {
			candidates = append(candidates, b)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	return p.choose(candidates)
}

// Check asks every backend whether it is ready, at the same time.
//
// Readiness, not liveness: a draining server is alive but should get nothing
// new (step 23). This is "active" checking. It notices a failure within one
// interval; the proxy's retry covers requests in the meantime.
func (p *Pool) Check(ctx context.Context, client *http.Client, log *slog.Logger) {
	var wg sync.WaitGroup
	for _, b := range p.backends {
		wg.Go(func() {
			ok := ready(ctx, client, b.URL)
			if b.healthy.Swap(ok) != ok {
				log.Info("backend health changed", "backend", b.URL.String(), "healthy", ok)
			}
		})
	}
	wg.Wait()
}

func ready(ctx context.Context, client *http.Client, base *url.URL) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.JoinPath("/readyz").String(), nil)
	if err != nil {
		return false
	}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	_ = res.Body.Close()
	return res.StatusCode < 300
}

// Watch checks on an interval until ctx is cancelled.
func (p *Pool) Watch(ctx context.Context, interval time.Duration, log *slog.Logger) {
	client := &http.Client{Timeout: min(interval, 2*time.Second)}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		p.Check(ctx, client, log)
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}
