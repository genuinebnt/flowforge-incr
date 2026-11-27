package e2e

import (
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

func flakyWorkflow(attempts, failures, backoff string) string {
	return `{"name":"w","tasks":[{"id":"a","duration_ms":1,"max_attempts":` + attempts +
		`,"fail_attempts":` + failures + `,"retry_backoff_ms":` + backoff + `}]}`
}

func TestRetriesUntilItSucceeds(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.expect(s.send("POST", "/v1/workflows", flakyWorkflow("3", "2", "50")), 201, nil)
	e := s.startExecution("w")
	if got := s.awaitStatus(e.ID, "succeeded").summary(); got != "succeeded: a=succeeded/3" {
		t.Fatalf("got %q", got)
	}
}

func TestGivesUpAfterMaxAttempts(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.expect(s.send("POST", "/v1/workflows", flakyWorkflow("2", "5", "50")), 201, nil)
	e := s.awaitStatus(s.startExecution("w").ID, "failed")
	if e.summary() != "failed: a=failed/2" || e.Tasks[0].Error != "simulated failure" {
		t.Fatalf("%s %q", e.summary(), e.Tasks[0].Error)
	}
}

// The wait is stored, so killing the server does not shorten or lose it.
func TestRetryWaitSurvivesRestart(t *testing.T) {
	db := pgtest.Schema(t)
	first := startServer(t, db)
	first.expect(first.send("POST", "/v1/workflows", flakyWorkflow("2", "1", "4000")), 201, nil)
	e := first.startExecution("w")
	first.await(e.ID, "the retry to be scheduled", func(e execution) bool {
		return e.Tasks[0].Status == "pending" && e.Tasks[0].Attempts == 1
	})
	first.kill()
	second := startServer(t, db)
	if r := second.send("GET", "/v1/executions/"+e.ID+"/explain", ""); !strings.Contains(r.body, "retrying in") {
		t.Fatalf("%s", r.body)
	}
	if got := second.awaitStatus(e.ID, "succeeded").summary(); got != "succeeded: a=succeeded/2" {
		t.Fatalf("got %q", got)
	}
}
