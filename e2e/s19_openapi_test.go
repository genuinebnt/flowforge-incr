package e2e

import (
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

func TestServesItsDescription(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	r := s.send("GET", "/v1/openapi.json", "")
	s.expect(r, 200, nil)
	if !strings.Contains(r.body, `"openapi": "3.1.0"`) {
		t.Fatalf("%.200s", r.body)
	}
}
