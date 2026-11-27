package e2e

import (
	"testing"

	"flowforge/internal/pgtest"
)

func slowThenQuick() spec {
	return newSpec(task{ID: "a", DurationMS: 60_000}, newTask("b", "a"))
}

func TestCancelRunning(t *testing.T) {
	db := pgtest.Schema(t)
	owner := startServer(t, db)
	owner.createWorkflow(slowThenQuick())
	e := owner.startExecution("w")
	owner.await(e.ID, "a to start", taskRunning("a"))

	// Ask through a second server, which does not own the execution.
	other := startServer(t, db)
	other.expect(other.send("POST", "/v1/executions/"+e.ID+"/cancel", ""), 202, nil)
	done := owner.awaitStatus(e.ID, "cancelled")
	if got, want := done.summary(), "cancelled: a=cancelled/1 b=skipped/0"; got != want {
		t.Fatalf("got %q", got)
	}
	// Cancelling again is harmless.
	other.expect(other.send("POST", "/v1/executions/"+e.ID+"/cancel", ""), 202, nil)
}

func TestCancelFinishedIsAConflict(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.createWorkflow(newSpec(newTask("a")))
	e := s.startExecution("w")
	s.awaitStatus(e.ID, "succeeded")
	s.expectError(s.send("POST", "/v1/executions/"+e.ID+"/cancel", ""), 409, "conflict")
	s.expectError(s.send("POST", "/v1/executions/ex-nope/cancel", ""), 404, "not_found")
}

// A request made while no server is able to act on it must survive.
func TestCancelSurvivesRestart(t *testing.T) {
	db := pgtest.Schema(t)
	first := startServer(t, db, "FLOWFORGE_MAX_EXECUTIONS=1")
	first.createWorkflow(slowThenQuick())
	busy := first.startExecution("w")
	first.await(busy.ID, "a to start", taskRunning("a"))
	waiting := first.startExecution("w") // queued: the only slot is taken
	first.expect(first.send("POST", "/v1/executions/"+waiting.ID+"/cancel", ""), 202, nil)
	first.expect(first.send("POST", "/v1/executions/"+busy.ID+"/cancel", ""), 202, nil)
	first.kill()

	second := startServer(t, db)
	for _, id := range []string{busy.ID, waiting.ID} {
		second.awaitStatus(id, "cancelled")
	}
}

func TestCLICancel(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.createWorkflow(slowThenQuick())
	e := s.startExecution("w")
	if r := runAPI(t, s.url, "execution", "cancel", e.ID); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	s.awaitStatus(e.ID, "cancelled")
}
