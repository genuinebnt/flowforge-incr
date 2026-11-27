package e2e

import (
	"slices"
	"strings"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

type execution struct {
	ID              string `json:"id"`
	WorkflowID      string `json:"workflow_id"`
	WorkflowVersion int    `json:"workflow_version"`
	Status          string `json:"status"`
	Tasks           []struct {
		ID       string `json:"id"`
		Status   string `json:"status"`
		Attempts int    `json:"attempts"`
		Error    string `json:"error"`
	} `json:"tasks"`
}

// summary renders "succeeded: a=succeeded/1 b=succeeded/1".
func (e execution) summary() string {
	out := []string{e.Status + ":"}
	for _, t := range e.Tasks {
		out = append(out, t.ID+"="+t.Status+"/"+string(rune('0'+t.Attempts)))
	}
	return strings.Join(out, " ")
}

func (s *server) createWorkflow(sp spec) {
	s.t.Helper()
	s.expect(s.send("POST", "/v1/workflows", sp.json(s.t)), 201, nil)
}

func (s *server) startExecution(workflow string) execution {
	s.t.Helper()
	var e execution
	r := s.send("POST", "/v1/workflows/"+workflow+"/executions", "")
	s.expect(r, 202, &e)
	if r.header.Get("Location") != "/v1/executions/"+e.ID {
		s.t.Fatalf("Location = %q", r.header.Get("Location"))
	}
	return e
}

func (s *server) execution(id string) execution {
	s.t.Helper()
	var e execution
	s.expect(s.send("GET", "/v1/executions/"+id, ""), 200, &e)
	return e
}

// await polls until the condition holds.
func (s *server) await(id string, what string, ok func(execution) bool) execution {
	s.t.Helper()
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		e := s.execution(id)
		if ok(e) {
			return e
		}
		if time.Now().After(deadline) {
			s.t.Fatalf("timed out waiting for %s; state %s", what, e.summary())
		}
	}
}

func (s *server) awaitStatus(id, status string) execution {
	s.t.Helper()
	return s.await(id, status, func(e execution) bool { return e.Status == status })
}

func taskRunning(task string) func(execution) bool {
	return func(e execution) bool {
		return slices.ContainsFunc(e.Tasks, func(t struct {
			ID       string `json:"id"`
			Status   string `json:"status"`
			Attempts int    `json:"attempts"`
			Error    string `json:"error"`
		}) bool {
			return t.ID == task && t.Status == "running"
		})
	}
}

func TestExecutionLifecycle(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.expectError(s.send("POST", "/v1/workflows/w/executions", ""), 404, "not_found")
	s.createWorkflow(newSpec(newTask("b", "a"), newTask("a")))

	// A long poll interval would make this slow if creating did not wake the
	// dispatcher.
	e := s.startExecution("w")
	if e.WorkflowID != "w" || e.WorkflowVersion != 1 {
		t.Fatalf("%+v", e)
	}
	done := s.awaitStatus(e.ID, "succeeded")
	if got, want := done.summary(), "succeeded: a=succeeded/1 b=succeeded/1"; got != want {
		t.Fatalf("got %q", got)
	}
	r := s.send("GET", "/v1/executions/"+e.ID+"/tasks", "")
	s.expect(r, 200, nil)
	if !strings.Contains(r.body, `"depends_on":["a"]`) {
		t.Fatalf("%s", r.body)
	}
	if list := s.send("GET", "/v1/executions", ""); !strings.Contains(list.body, e.ID) {
		t.Fatalf("%s", list.body)
	}
	s.expectError(s.send("GET", "/v1/executions/ex-nope", ""), 404, "not_found")
}

// Restarting the server, gracefully or not, needs no recovery command: the new
// process finds the unfinished work.
func TestServerRestartRecoversExecutions(t *testing.T) {
	for _, graceful := range []bool{true, false} {
		name := "SIGKILL"
		if graceful {
			name = "SIGTERM"
		}
		t.Run(name, func(t *testing.T) {
			db := pgtest.Schema(t)
			// A short drain, so that even a graceful stop interrupts b.
			first := startServer(t, db, "FLOWFORGE_DRAIN_TIMEOUT=100ms")
			first.createWorkflow(newSpec(newTask("a"), task{ID: "b", DurationMS: 1500, DependsOn: []string{"a"}}))
			e := first.startExecution("w")
			first.await(e.ID, "b to start", taskRunning("b"))
			if graceful {
				if code := first.stop(); code != 0 {
					t.Fatalf("exit %d", code)
				}
			} else {
				first.kill()
			}

			second := startServer(t, db)
			done := second.awaitStatus(e.ID, "succeeded")
			if got, want := done.summary(), "succeeded: a=succeeded/1 b=succeeded/2"; got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

// Two servers share one database. Each execution must still run exactly once.
func TestTwoServersNeverRunATaskTwice(t *testing.T) {
	db := pgtest.Schema(t)
	a, b := startServer(t, db), startServer(t, db)
	a.createWorkflow(newSpec(task{ID: "a", DurationMS: 100}, task{ID: "b", DurationMS: 100, DependsOn: []string{"a"}}))
	var ids []string
	for i := range 12 {
		ids = append(ids, []*server{a, b}[i%2].startExecution("w").ID)
	}
	for _, id := range ids {
		if got, want := a.awaitStatus(id, "succeeded").summary(), "succeeded: a=succeeded/1 b=succeeded/1"; got != want {
			t.Fatalf("got %q", got)
		}
	}
}
