package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

func flowFile(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "w.flow")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// The program and the hand-written JSON must describe the same workflow.
func TestExampleProgramMatchesTheJSON(t *testing.T) {
	for _, command := range []string{"validate", "order"} {
		fromJSON := run(t, command, "../examples/video-processing.json")
		fromFlow := run(t, command, "../examples/video-processing.flow")
		if fromFlow.code != 0 || fromFlow.stdout != fromJSON.stdout {
			t.Fatalf("%s: %+v vs %+v", command, fromFlow, fromJSON)
		}
	}
}

func TestCompileOutputIsValidJSONInput(t *testing.T) {
	r := run(t, "compile", "../examples/video-processing.flow")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if v := run(t, "validate", writeFile(t, r.stdout)); v.stdout != "ok: 6 tasks\n" {
		t.Fatalf("%+v", v)
	}
}

func TestProgramErrors(t *testing.T) {
	assertFails(t, run(t, "validate", flowFile(t, "workflow(\"w\")\ntask(\"a\", x)")), "w.flow", "line 2, column 11", "x is not defined")
	assertFails(t, run(t, "validate", flowFile(t, "workflow(\"w\")\ntask(\"a\", 1ms, [\"a\"])")), "cycle")
}
