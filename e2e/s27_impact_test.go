package e2e

import (
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

func TestImpact(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.createWorkflow(specExample())
	r := runAPI(t, s.url, "workflow", "impact", "w", "--task", "C", "--delay-ms", "3000")
	for _, want := range []string{"all downstream:    D\n", "slack:             2000 ms\n", "makes the workflow 1000 ms longer"} {
		if r.code != 0 || !strings.Contains(r.stdout, want) {
			t.Fatalf("lacks %q: %+v", want, r)
		}
	}
	s.expectError(s.send("GET", "/v1/workflows/w/impact?task=Z", ""), 404, "not_found", "Z")
	s.expectError(s.send("GET", "/v1/workflows/w/impact?task=C&delay_ms=-1", ""), 400, "invalid_request")
}
