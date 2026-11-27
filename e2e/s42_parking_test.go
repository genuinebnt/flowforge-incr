package e2e

import (
	"net/http"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

// With one dispatcher slot, an execution waiting a long time to retry must not
// stop another from running.
func TestParkedExecutionFreesItsSlot(t *testing.T) {
	db := pgtest.Schema(t)
	s := startServer(t, db, "FLOWFORGE_MAX_EXECUTIONS=1", "FLOWFORGE_PARK_AFTER=500ms",
		"FLOWFORGE_WAKE_TOKEN=wake-secret")
	s.expect(s.send("POST", "/v1/workflows", flakyWorkflow("2", "1", "6000")), 201, nil)
	slow := s.startExecution("w")
	s.await(slow.ID, "the retry", func(e execution) bool {
		return e.Tasks[0].Status == "pending" && e.Tasks[0].Attempts == 1
	})
	quick := newSpec(newTask("a"))
	quick.Name = "quick"
	s.createWorkflow(quick)
	began := time.Now()
	s.awaitStatus(s.startExecution("quick").ID, "succeeded")
	if time.Since(began) > 2*time.Second {
		t.Fatal("the parked execution held the only slot")
	}
	s.awaitStatus(slow.ID, "succeeded")
	if n := query(t, db, `SELECT count(*)::int FROM executions WHERE wake_at IS NOT NULL`); n != 0 {
		t.Fatal("wake_at not cleared")
	}

	wake := func(token string) int {
		req, err := http.NewRequest("POST", s.url+"/hooks/wake", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Wake-Token", token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		return res.StatusCode
	}
	if wake("wrong") != 401 || wake("wake-secret") != 204 {
		t.Fatal("wake hook")
	}
}
