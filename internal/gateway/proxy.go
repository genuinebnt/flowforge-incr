package gateway

import (
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"strings"
	"uuid"
)

// Gateway forwards requests to a pool.
type Gateway struct {
	Pool *Pool
	Log  *slog.Logger
	// Transport performs the requests to backends. Nil means the default.
	Transport http.RoundTripper
	// MaxInFlight bounds the API requests being forwarded at once. Zero means no
	// limit. Event streams are counted separately, since they are long-lived.
	MaxInFlight int
	// Retries limits how often another backend may be tried after a request may
	// have been sent. Nil allows a tenth of the requests, with a burst of ten.
	Retries *RetryBudget
}

var errNoBackend = errors.New("no healthy backend")

// Handler returns the gateway's HTTP handler.
func (g *Gateway) Handler() http.Handler {
	proxy := &httputil.ReverseProxy{
		// Rewrite starts from a request with the client's forwarding headers
		// already removed, so a client cannot pretend to be someone else.
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetXForwarded()
			if r.Out.Header.Get("X-Request-ID") == "" {
				r.Out.Header.Set("X-Request-ID", uuid.NewV7().String()) // a trace starts here
			}
		},
		// Negative means flush every write at once. Without it, event streams
		// would sit in the proxy's buffer.
		FlushInterval: -1,
		Transport:     &balancer{g},
		ErrorHandler:  g.fail,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if g.Pool.Pick(nil, nil) == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// Only the public API is forwarded. Everything else, including internal
	// routes, does not exist from outside.
	if g.Retries == nil {
		g.Retries = &RetryBudget{Ratio: 0.1, Burst: 10}
	}
	mux.Handle("/v1/", g.shed(proxy))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "no such route")
	})
	return mux
}

// shed refuses requests beyond the limit instead of queueing them.
//
// A queue in front of an overloaded system only adds waiting: callers time out
// and retry while their first request still sits in line. A quick refusal is
// cheap, and tells the caller to slow down.
func (g *Gateway) shed(next http.Handler) http.Handler {
	if g.MaxInFlight <= 0 {
		return next
	}
	requests := make(chan struct{}, g.MaxInFlight)
	streams := make(chan struct{}, g.MaxInFlight)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slots := requests
		if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
			slots = streams
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
			next.ServeHTTP(w, r)
		default:
			w.Header().Set("Retry-After", "1")
			writeError(w, http.StatusServiceUnavailable, "overloaded", "the server is overloaded; retry later")
		}
	})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, `{"error":{"code":"`+code+`","message":"`+message+`"}}`)
}

func (g *Gateway) fail(w http.ResponseWriter, r *http.Request, err error) {
	if r.Context().Err() != nil {
		return // the client went away
	}
	g.Log.Warn("proxy failed", "method", r.Method, "path", r.URL.Path, "error", err)
	if errors.Is(err, errNoBackend) {
		w.Header().Set("Retry-After", "1")
		writeError(w, http.StatusServiceUnavailable, "unavailable", "no server is available")
		return
	}
	writeError(w, http.StatusBadGateway, "bad_gateway", "the server could not be reached")
}

// balancer picks a backend for each attempt, and tries another if that is safe.
type balancer struct{ g *Gateway }

// repeatable reports whether sending the request twice has the effect of
// sending it once.
func repeatable(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	// Thanks to step 14, the server recognises the repeat.
	return r.Header.Get("Idempotency-Key") != "" && strings.HasSuffix(r.URL.Path, "/executions")
}

// neverSent reports whether the failure happened before the server could have
// seen anything: the connection was never made.
func neverSent(err error) bool {
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

// RoundTrip implements http.RoundTripper.
//
// Retrying a request that may have been carried out is how one order becomes
// two. So another backend is tried only if nothing was sent, or the request is
// repeatable, and never if its body has already been consumed.
func (b *balancer) RoundTrip(req *http.Request) (*http.Response, error) {
	transport := b.g.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	var tried []*Backend
	lastErr := errNoBackend
	b.g.Retries.Deposit()
	for {
		backend := b.g.Pool.Pick(tried, func(c *Backend) bool { return c.breaker.Ready() })
		if backend == nil {
			return nil, lastErr
		}
		tried = append(tried, backend)
		if !backend.breaker.Allow() {
			continue // another request took the trial
		}

		out := req.Clone(req.Context())
		out.URL.Scheme, out.URL.Host = backend.URL.Scheme, backend.URL.Host
		out.Host = backend.URL.Host
		if !repeatable(req) {
			// The retry rule has to hold below us too. Go's transport silently
			// sends a request again, on a broken reused connection, if it carries
			// either of these headers. Where we have not judged a repeat safe,
			// the header must not reach it.
			out.Header.Del("Idempotency-Key")
			out.Header.Del("X-Idempotency-Key")
		}
		res, err := b.send(transport, backend, out)
		switch {
		case err != nil && req.Context().Err() != nil:
			backend.breaker.Abandon() // the client left: says nothing about the backend
		case err != nil:
			backend.breaker.Record(false)
		default:
			// A 4xx is the caller's mistake. A 503 is a deliberate "not now"
			// (draining, shedding) that health checks handle.
			backend.breaker.Record(res.StatusCode < 500 || res.StatusCode == http.StatusServiceUnavailable)
		}
		if err == nil {
			return res, nil
		}
		lastErr = err
		hasBody := req.Body != nil && req.Body != http.NoBody && req.ContentLength != 0
		if req.Context().Err() != nil || !(neverSent(err) || (repeatable(req) && !hasBody)) {
			return nil, err
		}
		if hasBody {
			return nil, err // it may be partly read; we cannot send it again
		}
		// A connection that was never made cost the backend nothing, so only
		// other retries are charged to the budget.
		if !neverSent(err) && !b.g.Retries.Withdraw() {
			return nil, err
		}
		b.g.Log.Info("trying another backend", "failed", backend.URL.String(), "error", err)
	}
}

// send counts the request as in progress until its response body is closed, so
// a long stream keeps counting against its backend.
func (b *balancer) send(transport http.RoundTripper, backend *Backend, req *http.Request) (*http.Response, error) {
	backend.inflight.Add(1)
	res, err := transport.RoundTrip(req)
	if err != nil {
		backend.inflight.Add(-1)
		if neverSent(err) {
			backend.healthy.Store(false) // don't wait for the next check
		}
		return nil, err
	}
	res.Body = &countedBody{ReadCloser: res.Body, done: func() { backend.inflight.Add(-1) }}
	return res, nil
}

type countedBody struct {
	io.ReadCloser
	done   func()
	closed bool
}

func (c *countedBody) Close() error {
	if !c.closed {
		c.closed = true
		c.done()
	}
	return c.ReadCloser.Close()
}
