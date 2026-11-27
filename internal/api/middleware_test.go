package api

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"flowforge/internal/store/postgres"
)

type misbehaving struct {
	Store
	list func(context.Context) error
}

func (m misbehaving) Workflows(ctx context.Context, _ string, _ int) ([]postgres.WorkflowVersion, error) {
	return nil, m.list(ctx)
}

func get(t *testing.T, s *Server, headers ...string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var logs strings.Builder
	s.Log = slog.New(slog.NewJSONHandler(&logs, nil))
	req := httptest.NewRequest(http.MethodGet, "/v1/workflows", nil)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec, logs.String()
}

func TestPanicBecomes500AndIsLogged(t *testing.T) {
	s := &Server{Store: misbehaving{list: func(context.Context) error { panic("nil map") }}}
	rec, logs := get(t, s, RequestIDHeader, "abc-123")
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "nil map") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"request_id":"abc-123"`) {
		t.Fatalf("the caller needs the id to report the problem: %s", rec.Body)
	}
	for _, want := range []string{`"panic":"nil map"`, `"request_id":"abc-123"`, `"status":500`} {
		if !strings.Contains(logs, want) {
			t.Fatalf("logs lack %s: %s", want, logs)
		}
	}
}

func TestSlowRequestsTimeOut(t *testing.T) {
	s := &Server{
		RequestTimeout: 50 * time.Millisecond,
		Store:          misbehaving{list: func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }},
	}
	rec, _ := get(t, s)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"timeout"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestUnsafeRequestIDsAreReplaced(t *testing.T) {
	s := &Server{Store: misbehaving{list: func(context.Context) error { return nil }}}
	for _, bad := range []string{"a b", "x\"y", strings.Repeat("a", 101)} {
		rec, _ := get(t, s, RequestIDHeader, bad)
		if got := rec.Header().Get(RequestIDHeader); got == bad || got == "" {
			t.Errorf("%q kept as %q", bad, got)
		}
	}
}
