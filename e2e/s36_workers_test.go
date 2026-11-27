package e2e

import (
	"fmt"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

func queueServer(t *testing.T, db string, env ...string) *server {
	t.Helper()
	return startServer(t, db, append([]string{"FLOWFORGE_RUNNER=queue", "FLOWFORGE_INTERNAL_LISTEN=127.0.0.1:0",
		"FLOWFORGE_MAX_PARALLEL_TASKS=16", "FLOWFORGE_EXECUTION_CAPACITY=64", "FLOWFORGE_WORKERS=64"}, env...)...)
}

func wide(n, ms int) spec {
	s := newSpec()
	for i := range n {
		s.Tasks = append(s.Tasks, task{ID: fmt.Sprintf("t%02d", i), DurationMS: ms})
	}
	return s
}

func TestSeveralWorkersShareTheWork(t *testing.T) {
	db := pgtest.Schema(t)
	s := queueServer(t, db)
	binary := buildTool(t, "flowforge-worker", "FLOWFORGE_WORKER_BIN")
	for _, name := range []string{"w1", "w2", "w3"} {
		start(t, binary, "FLOWFORGE_SCHEDULER_URL="+s.internalURL, "FLOWFORGE_WORKER_NAME="+name,
			"FLOWFORGE_WORKER_CONCURRENCY=2")
	}
	s.createWorkflow(wide(12, 200))
	e := s.startExecution("w")
	s.awaitStatus(e.ID, "succeeded")
	if n := query(t, db, `SELECT count(DISTINCT worker)::int FROM jobs`); n != 3 {
		t.Fatalf("only %d workers took part", n)
	}
	// The workers' API must not be reachable through the public port.
	s.expectError(s.send("POST", "/internal/v1/jobs/lease", `{"worker":"x"}`), 404, "not_found")
}

// A worker is killed while holding jobs. Another takes them over when the
// leases expire.
func TestKilledWorkerIsReplaced(t *testing.T) {
	db := pgtest.Schema(t)
	s := queueServer(t, db)
	binary := buildTool(t, "flowforge-worker", "FLOWFORGE_WORKER_BIN")
	env := []string{"FLOWFORGE_SCHEDULER_URL=" + s.internalURL, "FLOWFORGE_LEASE_TTL=600ms", "FLOWFORGE_WORKER_CONCURRENCY=2"}
	doomed, _ := start(t, binary, append(env, "FLOWFORGE_WORKER_NAME=doomed")...)
	s.createWorkflow(wide(2, 1500))
	e := s.startExecution("w")
	deadline := time.Now().Add(15 * time.Second)
	for query(t, db, `SELECT count(*)::int FROM jobs WHERE worker = 'doomed' AND status = 'leased'`) < 2 {
		if time.Now().After(deadline) {
			t.Fatal("the first worker took no work")
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = doomed.Process.Kill()
	start(t, binary, append(env, "FLOWFORGE_WORKER_NAME=rescuer")...)
	s.awaitStatus(e.ID, "succeeded")
	if n := query(t, db, `SELECT count(*)::int FROM jobs WHERE worker = 'rescuer' AND lease_token = 2`); n != 2 {
		t.Fatalf("the rescuer finished %d jobs", n)
	}
}
