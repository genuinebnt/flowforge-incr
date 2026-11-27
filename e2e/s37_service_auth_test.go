package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

func TestWorkersMustAuthenticate(t *testing.T) {
	key := "e2e-service-key-0123456789-abcdefgh"
	db := pgtest.Schema(t)
	s := queueServer(t, db, "FLOWFORGE_SERVICE_AUTH=", "FLOWFORGE_SERVICE_KEYS="+key)

	res, err := (&http.Client{Timeout: 5 * time.Second}).Post(
		s.internalURL+"/internal/v1/jobs/lease", "application/json", strings.NewReader(`{"worker":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("unsigned request got %d", res.StatusCode)
	}

	binary := buildTool(t, "flowforge-worker", "FLOWFORGE_WORKER_BIN")
	// A worker with the wrong key gets nothing.
	start(t, binary, "FLOWFORGE_SCHEDULER_URL="+s.internalURL, "FLOWFORGE_WORKER_NAME=intruder",
		"FLOWFORGE_SERVICE_KEYS="+strings.Repeat("z", 40))
	s.createWorkflow(newSpec(newTask("a")))
	e := s.startExecution("w")
	time.Sleep(time.Second)
	if n := query(t, db, `SELECT count(*)::int FROM jobs WHERE status = 'queued'`); n != 1 {
		t.Fatal("the intruder was given work")
	}
	start(t, binary, "FLOWFORGE_SCHEDULER_URL="+s.internalURL, "FLOWFORGE_WORKER_NAME=honest",
		"FLOWFORGE_SERVICE_KEYS="+key)
	s.awaitStatus(e.ID, "succeeded")
	if n := query(t, db, `SELECT count(*)::int FROM jobs WHERE worker = 'honest'`); n != 1 {
		t.Fatal("the honest worker did not do the job")
	}
}
