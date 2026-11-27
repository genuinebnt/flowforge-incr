package gateway

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type testBackend struct {
	*httptest.Server
	hits     atomic.Int64
	notReady atomic.Bool
}

func backend(t *testing.T, name string) *testBackend {
	b := &testBackend{}
	b.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/readyz" {
			if b.notReady.Load() {
				w.WriteHeader(503)
			}
			return
		}
		b.hits.Add(1)
		w.Header().Set("X-Seen-Forwarded-For", r.Header.Get("X-Forwarded-For"))
		_, _ = io.WriteString(w, name)
	}))
	t.Cleanup(b.Close)
	return b
}

func gatewayOver(t *testing.T, strategy Strategy, backends ...*testBackend) (*Gateway, *httptest.Server) {
	t.Helper()
	var urls []string
	for _, b := range backends {
		urls = append(urls, b.URL)
	}
	pool, err := NewPool(urls, strategy)
	if err != nil {
		t.Fatal(err)
	}
	pool.Check(t.Context(), http.DefaultClient, slog.New(slog.DiscardHandler))
	g := &Gateway{Pool: pool, Log: slog.New(slog.DiscardHandler)}
	server := httptest.NewServer(g.Handler())
	t.Cleanup(server.Close)
	return g, server
}

func do(t *testing.T, method, url, body string, headers ...string) (int, string, http.Header) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(data), res.Header
}

func TestRoundRobinSharesEvenly(t *testing.T) {
	a, b, c := backend(t, "a"), backend(t, "b"), backend(t, "c")
	_, g := gatewayOver(t, RoundRobin(), a, b, c)
	for range 30 {
		do(t, "GET", g.URL+"/v1/x", "")
	}
	if a.hits.Load() != 10 || b.hits.Load() != 10 || c.hits.Load() != 10 {
		t.Fatal(a.hits.Load(), b.hits.Load(), c.hits.Load())
	}
}

func TestUnreadyBackendsGetNothing(t *testing.T) {
	a, b := backend(t, "a"), backend(t, "b")
	a.notReady.Store(true)
	_, g := gatewayOver(t, RoundRobin(), a, b)
	for range 6 {
		do(t, "GET", g.URL+"/v1/x", "")
	}
	if a.hits.Load() != 0 || b.hits.Load() != 6 {
		t.Fatal(a.hits.Load(), b.hits.Load())
	}
}

// A backend dies between health checks. Requests that never reached it go
// elsewhere, so clients see no error.
func TestDeadBackendIsRoutedAround(t *testing.T) {
	a, b := backend(t, "a"), backend(t, "b")
	_, g := gatewayOver(t, RoundRobin(), a, b)
	a.Close()
	for range 6 {
		if status, body, _ := do(t, "GET", g.URL+"/v1/x", ""); status != 200 || body != "b" {
			t.Fatal(status, body)
		}
	}
}

// A request that may have been carried out must not be sent again.
func TestUnsafeRequestsAreNotRetried(t *testing.T) {
	var attempts atomic.Int64
	drop := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/readyz" {
			return
		}
		attempts.Add(1)
		panic(http.ErrAbortHandler) // received, then the connection dies
	}
	a, b := httptest.NewServer(http.HandlerFunc(drop)), httptest.NewServer(http.HandlerFunc(drop))
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	_, g := gatewayOver(t, RoundRobin(), &testBackend{Server: a}, &testBackend{Server: b})

	for _, c := range []struct {
		method, path string
		headers      []string
		want         int64
	}{
		{"POST", "/v1/workflows/w/executions", nil, 1},
		{"POST", "/v1/executions/x/cancel", []string{"Idempotency-Key", "k"}, 1},
		{"POST", "/v1/workflows/w/executions", []string{"Idempotency-Key", "k"}, 2},
		{"GET", "/v1/executions", nil, 2},
	} {
		attempts.Store(0)
		status, _, _ := do(t, c.method, g.URL+c.path, "", c.headers...)
		// The transport may itself repeat an idempotent request on a reused
		// connection, so allow no fewer than wanted, and exactly one when unsafe.
		if status != 502 || (c.want == 1 && attempts.Load() != 1) || attempts.Load() < c.want {
			t.Fatalf("%s %s %v: status %d after %d attempts", c.method, c.path, c.headers, status, attempts.Load())
		}
	}
}

func TestOnlyThePublicAPIIsForwardedAndHeadersAreNotTrusted(t *testing.T) {
	a := backend(t, "a")
	_, g := gatewayOver(t, RoundRobin(), a)
	for _, path := range []string{"/internal/v1/jobs/lease", "/", "/v1x", "/v1/../internal/v1/jobs/lease"} {
		if status, _, _ := do(t, "GET", g.URL+path, ""); status == 200 && a.hits.Load() > 0 {
			t.Fatalf("%s reached a backend", path)
		}
	}
	_, _, header := do(t, "GET", g.URL+"/v1/x", "", "X-Forwarded-For", "6.6.6.6")
	if got := header.Get("X-Seen-Forwarded-For"); strings.Contains(got, "6.6.6.6") || got == "" {
		t.Fatalf("forwarded for %q", got)
	}
}

func TestLeastConnectionsPrefersTheIdleOne(t *testing.T) {
	busy, idle := &Backend{}, &Backend{}
	busy.inflight.Store(5)
	choose := LeastConnections()
	for range 10 {
		if choose([]*Backend{busy, idle}) != idle {
			t.Fatal("chose the busy one")
		}
	}
}

func TestNoBackendIsA503(t *testing.T) {
	a := backend(t, "a")
	a.notReady.Store(true)
	_, g := gatewayOver(t, RoundRobin(), a)
	status, body, header := do(t, "GET", g.URL+"/v1/x", "")
	if status != 503 || !strings.Contains(body, "unavailable") || header.Get("Retry-After") == "" {
		t.Fatal(status, body)
	}
	if status, _, _ := do(t, "GET", g.URL+"/readyz", ""); status != 503 {
		t.Fatal(status)
	}
}
