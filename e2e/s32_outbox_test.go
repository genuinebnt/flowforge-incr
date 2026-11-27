package e2e

import (
	"strings"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

// Events written while no relay runs are published once one starts.
func TestOutboxIsPublishedLater(t *testing.T) {
	db := pgtest.Schema(t)
	first := startServer(t, db)
	first.createWorkflow(newSpec(newTask("a")))
	e := first.startExecution("w")
	first.awaitStatus(e.ID, "succeeded")
	first.kill()

	second := startServer(t, db, "FLOWFORGE_PUBLISHER=stderr")
	want := `"type":"execution.succeeded"`
	for deadline := time.Now().Add(10 * time.Second); !strings.Contains(second.logs.String(), want); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never published:\n%s", second.logs)
		}
	}
	if n := strings.Count(second.logs.String(), `"execution_id":"`+e.ID+`"`); n != 5 {
		t.Fatalf("published %d messages, want 5", n)
	}
}
