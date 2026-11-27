package e2e

import (
	"regexp"
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

var executionLine = regexp.MustCompile(`(?m)^execution (ex-[0-9a-f-]+)$`)

// rows collapses column padding, which is not part of the contract.
func rows(output string) string {
	var lines []string
	for line := range strings.Lines(output) {
		lines = append(lines, strings.Join(strings.Fields(line), " "))
	}
	return "\n" + strings.Join(lines, "\n") + "\n"
}

func TestCLIAgainstServer(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	cli := func(args ...string) result { return runAPI(t, s.url, args...) }
	file := newSpec(newTask("b", "a"), newTask("a")).file(t)

	for _, want := range []string{"created w version 1 (2 tasks)\n", "unchanged w version 1 (2 tasks)\n"} {
		if r := cli("workflow", "create", file); r.code != 0 || r.stdout != want {
			t.Fatalf("%+v, want %q", r, want)
		}
	}
	if r := cli("workflow", "list"); r.code != 0 || !strings.Contains(rows(r.stdout), "\nw 1 2 ") {
		t.Fatalf("%+v", r)
	}
	if r := cli("workflow", "get", "w"); r.code != 0 || !strings.Contains(rows(r.stdout), "\nb 1 a\n") {
		t.Fatalf("%+v", r)
	}

	r := cli("run", "w", "--wait")
	match := executionLine.FindStringSubmatch(r.stdout)
	if r.code != 0 || match == nil || !strings.HasSuffix(r.stdout, "execution "+match[1]+" succeeded\n") ||
		!strings.Contains(r.stdout, "task b succeeded\n") {
		t.Fatalf("%+v", r)
	}
	id := match[1]
	if r := cli("execution", "get", id); r.code != 0 || !strings.Contains(rows(r.stdout), "\nb succeeded 1\n") {
		t.Fatalf("%+v", r)
	}
	if r := cli("execution", "list"); r.code != 0 || !strings.Contains(r.stdout, id) {
		t.Fatalf("%+v", r)
	}
	if r := cli("run", "w"); r.code != 0 || !executionLine.MatchString(r.stdout) {
		t.Fatalf("%+v", r)
	}
}

func TestCLIErrors(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	assertFails(t, runAPI(t, s.url, "run", "nope"), "nope", "not found")
	assertFails(t, runAPI(t, s.url, "execution", "get", "ex-nope"), "not found")
	assertFails(t, runAPI(t, s.url, "workflow", "create", newSpec(newTask("a", "a")).file(t)), "cycle")
	assertFails(t, runAPI(t, "http://127.0.0.1:1", "workflow", "list"), "call the API")
	assertFails(t, runAPI(t, "not a url", "workflow", "list"), "invalid API URL")
}
