// Package e2e tests the compiled program from the outside: arguments, stdout,
// stderr and exit codes. It imports none of the program's logic.
//
// That makes these tests the specification for a port. Set FLOWFORGE_BIN to run
// them against any other binary, for example your own implementation:
//
//	FLOWFORGE_BIN=/path/to/your/flowforge go test ./e2e/
package e2e

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var binary string

// TestMain builds the program once for the whole package, unless FLOWFORGE_BIN
// names one to use instead.
func TestMain(m *testing.M) {
	if binary = os.Getenv("FLOWFORGE_BIN"); binary != "" {
		os.Exit(m.Run())
	}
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

func run(t *testing.T, args ...string) result {
	t.Helper()
	return runCmd(t, command("", args...))
}

func runCmd(t *testing.T, cmd *exec.Cmd) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	// A non-zero exit is a result to inspect, not a failure to run.
	if _, ok := errors.AsType[*exec.ExitError](err); err != nil && !ok {
		t.Fatal(err)
	}
	return result{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()}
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

// chain returns c0 <- c1 <- c2 <- ... : each task depends on the one before.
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

// assertFails checks the error contract: exit 1, nothing on stdout, and every
// fragment somewhere on stderr.
func assertFails(t *testing.T, r result, fragments ...string) {
	t.Helper()
	if r.code != 1 || r.stdout != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q; want exit 1 and empty stdout", r.code, r.stdout, r.stderr)
	}
	if slices.ContainsFunc(fragments, func(f string) bool { return !strings.Contains(r.stderr, f) }) {
		t.Fatalf("stderr %q lacks one of %q", r.stderr, fragments)
	}
}

// command prepares the binary with a database URL. The variable is always set,
// even to "", so a developer's own value never leaks into a test.
func command(databaseURL string, args ...string) *exec.Cmd {
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), "FLOWFORGE_DATABASE_URL="+databaseURL)
	return cmd
}

func runDB(t *testing.T, databaseURL string, args ...string) result {
	t.Helper()
	return runCmd(t, command(databaseURL, args...))
}
