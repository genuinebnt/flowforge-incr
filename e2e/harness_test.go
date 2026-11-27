// Package e2e tests the compiled binary through its command line: arguments,
// stdout, stderr and exit codes. It imports no engine code.
package e2e

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "flowforge-e2e-")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, "flowforge")
	build := exec.Command("go", "build", "-o", binary, "../cmd/flowforge")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type result struct {
	code           int
	stdout, stderr string
}

func command(databaseURL string, args ...string) *exec.Cmd {
	cmd := exec.Command(binary, args...)
	// Always set the variable, so a developer's own value never leaks in.
	cmd.Env = append(os.Environ(), "FLOWFORGE_DATABASE_URL="+databaseURL)
	return cmd
}

func runDB(t *testing.T, databaseURL string, args ...string) result {
	t.Helper()
	cmd := command(databaseURL, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if _, ok := errors.AsType[*exec.ExitError](err); err != nil && !ok {
		t.Fatal(err)
	}
	return result{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

func run(t *testing.T, args ...string) result {
	t.Helper()
	return runDB(t, "", args...)
}

func writeFile(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "workflow.json")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

type task struct {
	ID         string   `json:"id"`
	DurationMS int      `json:"duration_ms"`
	DependsOn  []string `json:"depends_on"`
}

type spec struct {
	Name  string `json:"name"`
	Tasks []task `json:"tasks"`
}

func (s spec) file(t *testing.T) string {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return writeFile(t, string(data))
}

func newTask(id string, deps ...string) task { return task{ID: id, DurationMS: 1, DependsOn: deps} }

func newSpec(tasks ...task) spec { return spec{Name: "w", Tasks: tasks} }

func chain(n int) spec {
	s := spec{Name: "chain", Tasks: []task{}}
	for i := range n {
		t := newTask(fmt.Sprintf("c%d", i))
		if i > 0 {
			t.DependsOn = []string{fmt.Sprintf("c%d", i-1)}
		}
		s.Tasks = append(s.Tasks, t)
	}
	return s
}

// randomDAG returns a valid workflow whose declaration order is not already
// topological.
func randomDAG(r *rand.Rand, n, percent int) spec {
	tasks := make([]task, n)
	for i := range tasks {
		tasks[i] = task{ID: fmt.Sprintf("t%d", i), DurationMS: 1}
	}
	hidden := r.Perm(n)
	for pos, v := range hidden {
		for _, u := range hidden[:pos] {
			if r.IntN(100) < percent {
				tasks[v].DependsOn = append(tasks[v].DependsOn, fmt.Sprintf("t%d", u))
			}
		}
	}
	shuffle(r, tasks)
	return spec{Name: "dag", Tasks: tasks}
}

func shuffle(r *rand.Rand, tasks []task) {
	r.Shuffle(len(tasks), func(i, j int) { tasks[i], tasks[j] = tasks[j], tasks[i] })
}

func orderOf(t *testing.T, s spec) []string {
	t.Helper()
	r := run(t, "order", s.file(t))
	if r.code != 0 {
		t.Fatalf("order: exit %d, stderr %q", r.code, r.stderr)
	}
	return strings.Fields(r.stdout)
}

// assertValidOrder: every task exactly once, after all of its dependencies.
func assertValidOrder(t *testing.T, s spec, order []string) {
	t.Helper()
	if len(order) != len(s.Tasks) {
		t.Fatalf("order has %d entries for %d tasks", len(order), len(s.Tasks))
	}
	position := make(map[string]int, len(order))
	for i, id := range order {
		position[id] = i
	}
	if len(position) != len(order) {
		t.Fatalf("order repeats a task: %v", order)
	}
	for _, task := range s.Tasks {
		at, ok := position[task.ID]
		if !ok {
			t.Fatalf("task %s is missing", task.ID)
		}
		for _, d := range task.DependsOn {
			if position[d] >= at {
				t.Fatalf("%s must come before %s: %v", d, task.ID, order)
			}
		}
	}
}

// assertFails checks the error contract: exit 1, nothing on stdout, and every
// fragment on stderr.
func assertFails(t *testing.T, r result, fragments ...string) {
	t.Helper()
	if r.code != 1 || r.stdout != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q; want exit 1 and empty stdout", r.code, r.stdout, r.stderr)
	}
	if slices.ContainsFunc(fragments, func(f string) bool { return !strings.Contains(r.stderr, f) }) {
		t.Fatalf("stderr %q lacks one of %q", r.stderr, fragments)
	}
}
