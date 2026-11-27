package e2e

import (
	"bufio"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

func (s spec) create(t *testing.T, db string) {
	t.Helper()
	if r := runDB(t, db, "workflow", "create", s.file(t)); r.code != 0 {
		t.Fatalf("create: %+v", r)
	}
}

var executionLine = regexp.MustCompile(`(?m)^execution (ex-[0-9a-f-]+)$`)

func assertShows(t *testing.T, db, id string, rows ...string) {
	t.Helper()
	r := runDB(t, db, "execution", "get", id)
	if r.code != 0 {
		t.Fatalf("get: %+v", r)
	}
	// Column widths are not part of the contract.
	var lines []string
	for line := range strings.Lines(r.stdout) {
		lines = append(lines, strings.Join(strings.Fields(line), " "))
	}
	got := "\n" + strings.Join(lines, "\n") + "\n"
	for _, row := range rows {
		if !strings.Contains(got, "\n"+row+"\n") {
			t.Fatalf("missing line %q in:\n%s", row, got)
		}
	}
}

func TestDatabaseCommandsNeedAURL(t *testing.T) {
	assertFails(t, run(t, "workflow", "list"), "FLOWFORGE_DATABASE_URL")
}

func TestCreateRunAndInspect(t *testing.T) {
	db := pgtest.Schema(t)
	s := newSpec(newTask("b", "a"), newTask("a"))

	for _, want := range []string{"created w version 1 (2 tasks)\n", "unchanged w version 1 (2 tasks)\n"} {
		if r := runDB(t, db, "workflow", "create", s.file(t)); r.code != 0 || r.stdout != want {
			t.Fatalf("%+v, want %q", r, want)
		}
	}
	if r := runDB(t, db, "workflow", "list"); r.code != 0 || !strings.Contains(r.stdout, "w ") {
		t.Fatalf("%+v", r)
	}

	r := runDB(t, db, "run", "w")
	match := executionLine.FindStringSubmatch(r.stdout)
	if r.code != 0 || match == nil {
		t.Fatalf("%+v", r)
	}
	id := match[1]
	want := "execution " + id + "\ntask a running\ntask a succeeded\ntask b running\ntask b succeeded\n" +
		"execution " + id + " succeeded\n"
	if r.stdout != want {
		t.Fatalf("stdout:\n%s\nwant:\n%s", r.stdout, want)
	}
	assertShows(t, db, id, "status: succeeded", "a succeeded 1", "b succeeded 1")

	if r := runDB(t, db, "execution", "list"); r.code != 0 || !strings.Contains(r.stdout, id) {
		t.Fatalf("%+v", r)
	}
	if r := runDB(t, db, "recover"); r.code != 0 || r.stdout != "nothing to recover\n" {
		t.Fatalf("%+v", r)
	}
}

func TestDatabaseErrors(t *testing.T) {
	db := pgtest.Schema(t)
	assertFails(t, runDB(t, db, "run", "nope"), "nope", "not found")
	assertFails(t, runDB(t, db, "execution", "get", "ex-nope"), "not found")
	assertFails(t, runDB(t, db, "execution", "resume", "ex-nope"), "not found")
	bad := newSpec(newTask("a", "a"))
	assertFails(t, runDB(t, db, "workflow", "create", bad.file(t)), "cycle")
}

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
