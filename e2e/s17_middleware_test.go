package e2e

import (
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

func TestRequestIDs(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	r := s.send("GET", "/v1/workflows/nope", "", "X-Request-ID", "trace-me-42")
	if r.header.Get("X-Request-ID") != "trace-me-42" || !strings.Contains(r.body, `"request_id":"trace-me-42"`) {
		t.Fatalf("%v %s", r.header, r.body)
	}
	if generated := s.send("GET", "/healthz", "").header.Get("X-Request-ID"); generated == "" {
		t.Fatal("an id must be generated")
	}
	s.stop()
	if logs := s.logs.String(); !strings.Contains(logs, `"request_id":"trace-me-42"`) {
		t.Fatalf("not in the logs: %s", logs)
	}
}
