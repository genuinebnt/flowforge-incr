package e2e

import (
	"testing"

	"flowforge/internal/pgtest"
)

func TestTasksRunThroughTheQueue(t *testing.T) {
	db := pgtest.Schema(t)
	s := startServer(t, db, "FLOWFORGE_RUNNER=queue", "FLOWFORGE_EMBEDDED_WORKERS=3")
	s.createWorkflow(newSpec(newTask("a"), newTask("b", "a"), newTask("c", "a"), newTask("d", "b", "c")))
	e := s.startExecution("w")
	s.awaitStatus(e.ID, "succeeded")
	if n := query(t, db, `SELECT count(*)::int FROM jobs WHERE status = 'done' AND worker = 'embedded'`); n != 4 {
		t.Fatalf("%d jobs done by workers", n)
	}
}
