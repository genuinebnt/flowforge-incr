package e2e

import (
	"fmt"
	"testing"
)

func TestValidateCountsTasks(t *testing.T) {
	for _, n := range []int{0, 1, 2, 5, 40} {
		r := run(t, "validate", chain(n).file(t))
		if want := fmt.Sprintf("ok: %d tasks\n", n); r.code != 0 || r.stdout != want {
			t.Fatalf("n=%d: got %+v, want stdout %q", n, r, want)
		}
	}
}

func TestDependsOnIsOptional(t *testing.T) {
	r := run(t, "validate", writeFile(t, `{"name":"w","tasks":[{"id":"a","duration_ms":1}]}`))
	if r.code != 0 || r.stdout != "ok: 1 tasks\n" {
		t.Fatalf("%+v", r)
	}
}
