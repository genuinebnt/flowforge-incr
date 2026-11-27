package e2e

import "testing"

func TestReferences(t *testing.T) {
	ok := newSpec(newTask("a"), newTask("b", "a"), newTask("c", "a", "b"))
	if r := run(t, "validate", ok.file(t)); r.code != 0 || r.stdout != "ok: 3 tasks\n" {
		t.Fatalf("%+v", r)
	}

	ghost := newSpec(newTask("a"), newTask("b", "ghost"))
	assertFails(t, run(t, "validate", ghost.file(t)), "unknown dependency", "ghost")

	dup := newSpec(newTask("a"), newTask("dup"), newTask("dup", "a"))
	assertFails(t, run(t, "validate", dup.file(t)), "duplicate", "dup")

	big := chain(300)
	big.Tasks[299].DependsOn = append(big.Tasks[299].DependsOn, "missing-one")
	assertFails(t, run(t, "validate", big.file(t)), "unknown dependency", "missing-one")
}
