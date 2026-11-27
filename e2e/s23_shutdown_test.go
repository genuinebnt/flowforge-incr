package e2e

import (
	"testing"

	"flowforge/internal/pgtest"
)

// With time to drain, the running task finishes and is not repeated, and no new
// task starts.
func TestGracefulShutdownDrains(t *testing.T) {
	db := pgtest.Schema(t)
	first := startServer(t, db, "FLOWFORGE_DRAIN_TIMEOUT=10s")
	first.createWorkflow(newSpec(task{ID: "a", DurationMS: 1000}, newTask("b", "a")))
	e := first.startExecution("w")
	first.await(e.ID, "a to start", taskRunning("a"))
	if code := first.stop(); code != 0 {
		t.Fatalf("exit %d", code)
	}
	second := startServer(t, db)
	done := second.awaitStatus(e.ID, "succeeded")
	if got := done.summary(); got != "succeeded: a=succeeded/1 b=succeeded/1" {
		t.Fatalf("got %q", got)
	}
}
