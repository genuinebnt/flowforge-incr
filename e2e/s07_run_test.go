package e2e

import (
	"bufio"
	"os/exec"
	"strings"
	"syscall"
	"testing"
)

func TestRunPrintsProgressInOrder(t *testing.T) {
	r := run(t, "run", newSpec(newTask("b", "a"), newTask("a")).file(t))
	want := "task a running\ntask a succeeded\ntask b running\ntask b succeeded\nworkflow w succeeded\n"
	if r.code != 0 || r.stdout != want {
		t.Fatalf("%+v, want stdout:\n%s", r, want)
	}
}

func TestRunRejectsInvalidWorkflows(t *testing.T) {
	assertFails(t, run(t, "run", newSpec(newTask("a", "a")).file(t)), "cycle")
}

// Progress must arrive while the run is going, and a signal must stop it
// cleanly instead of killing it.
func TestRunCanBeInterrupted(t *testing.T) {
	s := newSpec(task{ID: "slow", DurationMS: 60_000})
	cmd := exec.Command(binary, "run", s.file(t))
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	lines := bufio.NewScanner(stdout)
	if !lines.Scan() || lines.Text() != "task slow running" {
		t.Fatalf("first line %q", lines.Text())
	}
	if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	for lines.Scan() {
	}
	_ = cmd.Wait()
	if cmd.ProcessState.ExitCode() != 1 || !strings.Contains(stderr.String(), "interrupted") {
		t.Fatalf("exit %d, stderr %q", cmd.ProcessState.ExitCode(), stderr.String())
	}
}
