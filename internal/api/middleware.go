package api

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
	"uuid"
)

// Middleware is behaviour every request needs, written once as a handler that
// wraps another. The order of wrapping matters. From the outside in:
//
//	request id -> access log -> panic recovery -> timeout -> routes
//
// The id comes first so that everything inside can log it. Logging is outside
// recovery so that a panicking request is still logged, with its 500.
//
// Port note: this is what tower layers do in axum.
func (s *Server) middleware(next http.Handler) http.Handler {
	timeout := s.RequestTimeout
	if timeout <= 0 {
		timeout = defaultRequestTimeout
	}
	return withRequestID(s.accessLog(s.recoverPanics(withTimeout(timeout, next))))
}

const defaultRequestTimeout = 15 * time.Second

// RequestIDHeader carries a correlation id: one value that follows a request
// through every service and log line it touches.
const RequestIDHeader = "X-Request-ID"

type requestIDKey struct{}

// RequestID returns the correlation id of the request in ctx, or "".
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A caller's id is kept, so a trace can start upstream. It is also
		// untrusted input that ends up in logs, so only harmless ones survive.
		id := r.Header.Get(RequestIDHeader)
		if !safeID(id) {
			id = uuid.NewV7().String()
		}
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

func safeID(id string) bool {
	if id == "" || len(id) > 100 {
		return false
	}
	for _, c := range id {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.':
		default:
			return false
		}
	}
	return true
}

type routeKey struct{}

type routeHolder struct{ pattern string }

// named records which route is serving a request.
func named(pattern string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if holder, ok := r.Context().Value(routeKey{}).(*routeHolder); ok {
			holder.pattern = pattern
		}
		next(w, r)
	}
}

// statusRecorder remembers what was sent, for logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the real writer, which streaming
// needs. Wrapping a ResponseWriter without this silently removes features.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (s *Server) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}
		// The router runs deeper down. It writes the route it matched into this
		// holder, which stays "unmatched" for requests that match none, so that
		// strangers cannot create new label values.
		matched := &routeHolder{"unmatched"}
		next.ServeHTTP(recorder, r.WithContext(context.WithValue(r.Context(), routeKey{}, matched)))
		if s.Measure != nil {
			s.Measure(r.Context(), matched.pattern, recorder.status, time.Since(start))
		}
		level := slog.LevelInfo
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			level = slog.LevelDebug // probes arrive constantly and say nothing
		}
		// Headers and bodies are never logged: they hold credentials and data.
		s.Log.LogAttrs(r.Context(), level, "request",
			slog.String("request_id", RequestID(r.Context())),
			slog.String("method", r.Method),
			slog.String("path", r.URL.EscapedPath()),
			slog.Int("status", recorder.status),
			slog.Duration("duration", time.Since(start)))
	})
}

// recoverPanics turns a bug in one request into a 500 for that request.
func (s *Server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			value := recover()
			if value == nil {
				return
			}
			if value == http.ErrAbortHandler { // net/http's own way to abort
				panic(value)
			}
			s.Log.ErrorContext(r.Context(), "panic", "request_id", RequestID(r.Context()),
				"panic", value, "stack", string(debug.Stack()))
			// If a response has started, this write is ignored by net/http.
			writeError(w, http.StatusInternalServerError, "internal", "internal error")
		}()
		next.ServeHTTP(w, r)
	})
}

// withTimeout gives each request a deadline. It reaches the database through
// the context, so a slow query is abandoned instead of piling up.
func withTimeout(d time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A stream is meant to stay open. It limits each write instead.
		if wantsStream(r) && strings.HasSuffix(r.URL.Path, "/events") {
			next.ServeHTTP(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), d)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
