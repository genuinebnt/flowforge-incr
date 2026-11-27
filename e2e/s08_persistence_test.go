package e2e

import (
	"regexp"
	"strings"
	"testing"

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
