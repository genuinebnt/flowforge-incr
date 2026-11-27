package e2e

import (
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

func TestExplain(t *testing.T) {
	s := startServer(t, pgtest.Schema(t), "FLOWFORGE_MAX_PARALLEL_TASKS=1")
	s.createWorkflow(newSpec(task{ID: "long", DurationMS: 60_000}, task{ID: "other", DurationMS: 5},
		newTask("last", "long", "other")))
	e := s.startExecution("w")
	s.await(e.ID, "long to start", taskRunning("long"))
	r := runAPI(t, s.url, "execution", "explain", e.ID)
	got := rows(r.stdout)
	for _, want := range []string{
		"\nlong running running, attempt 1\n",
		"\nother ready ready, 1 of 1 in line (critical-path policy: 6 ms of chained work remains from here); all 1 slots of this execution are in use\n",
		"\nlast blocked waiting for long, other\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("lacks %q in:%s", want, got)
		}
	}
}
