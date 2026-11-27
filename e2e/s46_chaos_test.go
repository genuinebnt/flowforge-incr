package e2e

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

// checkHistory verifies one execution's event log against the rules of the
// state machine and the dependency graph.
func checkHistory(t *testing.T, s *server, id string, sp spec) {
	t.Helper()
	var list struct {
		Items []loggedEvent `json:"items"`
	}
	s.expect(s.send("GET", "/v1/executions/"+id+"/events", ""), 200, &list)
	deps := map[string][]string{}
	for _, task := range sp.Tasks {
		deps[task.ID] = task.DependsOn
	}
	succeeded, running := map[string]bool{}, map[string]bool{}
	for i, e := range list.Items {
		fail := func(why string) {
			t.Fatalf("%s event %d (%s %s): %s\n%+v", id, e.Seq, e.Type, e.TaskID, why, list.Items)
		}
		if e.Seq != int64(i+1) {
			fail("gap in the numbering")
		}
		switch e.Type {
		case "task.started":
			if succeeded[e.TaskID] {
				fail("a finished task was started again")
			}
			for _, d := range deps[e.TaskID] {
				if !succeeded[d] {
					fail("started before " + d + " succeeded")
				}
			}
			running[e.TaskID] = true
		case "task.succeeded":
			if !running[e.TaskID] || succeeded[e.TaskID] {
				fail("succeeded without running, or twice")
			}
			succeeded[e.TaskID] = true
		case "execution.succeeded":
			if i != len(list.Items)-1 || len(succeeded) != len(sp.Tasks) {
				fail("ended early")
			}
		}
	}
	if len(list.Items) == 0 || list.Items[len(list.Items)-1].Type != "execution.succeeded" {
		t.Fatalf("%s did not end in success: %+v", id, list.Items)
	}
}

// While executions run, servers and workers are killed at random and replaced.
// Afterwards every execution must have succeeded with a legal history. The
// seed is logged: set it to replay the same choices (timing still varies).
func TestChaos(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	seed := uint64(time.Now().UnixNano())
	if fixed, err := strconv.ParseUint(os.Getenv("FLOWFORGE_CHAOS_SEED"), 10, 64); err == nil {
		seed = fixed
	}
	t.Logf("FLOWFORGE_CHAOS_SEED=%d", seed)
	r := rand.New(rand.NewPCG(seed, 46))

	db := pgtest.Schema(t)
	// Both servers share one internal address after a restart, so each keeps a
	// fixed one.
	var addresses = []string{freeAddress(t), freeAddress(t)}
	newServer := func(i int) *server {
		return queueServer(t, db, "FLOWFORGE_INTERNAL_LISTEN="+addresses[i], "FLOWFORGE_DRAIN_TIMEOUT=200ms")
	}
	servers := []*server{newServer(0), newServer(1)}
	binary := buildTool(t, "flowforge-worker", "FLOWFORGE_WORKER_BIN")
	newWorker := func(i int) *exec.Cmd {
		cmd, _ := start(t, binary, "FLOWFORGE_SCHEDULER_URL=http://"+addresses[i%2],
			"FLOWFORGE_WORKER_NAME="+fmt.Sprintf("w%d-%d", i, r.IntN(1_000_000)),
			"FLOWFORGE_LEASE_TTL=1s", "FLOWFORGE_WORKER_CONCURRENCY=4")
		return cmd
	}
	var workers []*exec.Cmd
	for i := range 4 {
		workers = append(workers, newWorker(i))
	}

	var specs []spec
	var ids []string
	for i := range 8 {
		sp := randomDAG(r, 8, 25)
		sp.Name = fmt.Sprintf("chaos-%d", i)
		for k := range sp.Tasks {
			sp.Tasks[k].DurationMS = 50 + r.IntN(300)
		}
		servers[0].createWorkflow(sp)
		specs = append(specs, sp)
		ids = append(ids, servers[i%2].startExecution(sp.Name).ID)
	}

	for round := range 8 {
		time.Sleep(time.Duration(200+r.IntN(400)) * time.Millisecond)
		if r.IntN(3) == 0 {
			i := r.IntN(2)
			t.Logf("round %d: kill server %d", round, i)
			servers[i].kill()
			servers[i] = newServer(i)
		} else {
			i := r.IntN(len(workers))
			t.Logf("round %d: kill worker %d", round, i)
			_ = workers[i].Process.Kill()
			_ = workers[i].Wait()
			workers[i] = newWorker(i)
		}
	}

	for _, id := range ids {
		deadline := time.Now().Add(60 * time.Second)
		for servers[0].execution(id).Status != "succeeded" {
			e := servers[0].execution(id)
			// A job whose worker was lost five times fails on purpose; random
			// kills should not manage that.
			if time.Now().After(deadline) || slices.Contains([]string{"failed", "cancelled"}, e.Status) {
				t.Fatalf("%s: %s", id, e.summary())
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	for i, id := range ids {
		checkHistory(t, servers[0], id, specs[i])
	}
}
