package e2e

import (
	"bufio"
	"strings"
	"syscall"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

// The Phase 1 exit criterion: state survives the death of the process, and a
// new process finishes the work without redoing what was recorded.
func TestStateSurvivesProcessDeath(t *testing.T) {
	cases := []struct {
		name     string
		signal   syscall.Signal
		resume   []string // command that continues the work
		graceful bool
	}{
		{"SIGKILL then resume", syscall.SIGKILL, []string{"execution", "resume"}, false},
		{"SIGKILL then recover", syscall.SIGKILL, []string{"recover"}, false},
		{"SIGINT then resume", syscall.SIGINT, []string{"execution", "resume"}, true},
		{"SIGTERM then recover", syscall.SIGTERM, []string{"recover"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := pgtest.Schema(t)
			// b is long enough that the signal always arrives while it runs.
			slow := task{ID: "b", DurationMS: 2000, DependsOn: []string{"a"}}
			newSpec(newTask("a"), slow, newTask("c", "b")).create(t, db)

			first := command(db, "run", "w")
			var stderr strings.Builder
			first.Stderr = &stderr
			stdout, err := first.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := first.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = first.Process.Kill() })

			var id string
			lines := bufio.NewScanner(stdout)
			for lines.Scan() {
				if m := executionLine.FindStringSubmatch(lines.Text()); m != nil {
					id = m[1]
				}
				if lines.Text() == "task b running" {
					break
				}
			}
			if id == "" || lines.Text() != "task b running" {
				t.Fatalf("never saw b start; stderr %q", stderr.String())
			}

			// While its owner is alive, nobody else may run it.
			assertShows(t, db, id, "status: running", "b running 1")
			busy := runDB(t, db, "execution", "resume", id)
			if busy.code != 1 || busy.stdout != "" || !strings.Contains(busy.stderr, "another process") {
				t.Fatalf("resume of a live execution: %+v", busy)
			}

			if err := first.Process.Signal(c.signal); err != nil {
				t.Fatal(err)
			}
			for lines.Scan() {
			}
			_ = first.Wait()
			if c.graceful {
				if code := first.ProcessState.ExitCode(); code != 1 || !strings.Contains(stderr.String(), "execution resume "+id) {
					t.Fatalf("exit %d, stderr %q", code, stderr.String())
				}
			}
			assertShows(t, db, id, "status: running", "a succeeded 1", "b running 1", "c pending 0")

			args := c.resume
			if args[0] == "execution" {
				args = append(args, id)
			}
			// After SIGKILL the server needs a moment to notice and unlock.
			r := untilNotBusy(t, db, args...)
			if r.code != 0 || strings.Contains(r.stdout, "task a ") {
				t.Fatalf("%+v", r)
			}
			assertShows(t, db, id, "status: succeeded", "a succeeded 1", "b succeeded 2", "c succeeded 1")
		})
	}
}

func untilNotBusy(t *testing.T, db string, args ...string) result {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		r := runDB(t, db, args...)
		if !strings.Contains(r.stderr, "another process") || time.Now().After(deadline) {
			return r
		}
	}
}
