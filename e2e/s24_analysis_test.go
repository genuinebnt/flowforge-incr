package e2e

import (
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

func specExample() spec {
	return newSpec(task{ID: "A", DurationMS: 2000},
		task{ID: "B", DurationMS: 5000, DependsOn: []string{"A"}},
		task{ID: "C", DurationMS: 3000, DependsOn: []string{"A"}},
		task{ID: "D", DurationMS: 2000, DependsOn: []string{"B", "C"}})
}

func TestAnalysis(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.createWorkflow(specExample())
	r := s.send("GET", "/v1/workflows/w/analysis", "")
	s.expect(r, 200, nil)
	for _, want := range []string{`"makespan_ms":9000`, `"total_work_ms":12000`, `"critical_path":["A","B","D"]`, `"slack_ms":2000`} {
		if !strings.Contains(r.body, want) {
			t.Fatalf("lacks %s: %s", want, r.body)
		}
	}
	got := runAPI(t, s.url, "workflow", "analyze", "w")
	if got.code != 0 || !strings.Contains(got.stdout, "critical path: A -> B -> D") ||
		!strings.Contains(rows(got.stdout), "\nC 2000 4000 2000\n") {
		t.Fatalf("%+v", got)
	}
}
