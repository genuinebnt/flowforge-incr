package e2e

import (
	"strings"
	"testing"
)

func TestDisassembleCommand(t *testing.T) {
	r := run(t, "disassemble", flowFile(t, "workflow(\"w\")\nlet x = 1 + 2"))
	for _, want := range []string{"call    workflow/1", "binary  +", "store   0 (x)"} {
		if r.code != 0 || !strings.Contains(r.stdout, want) {
			t.Fatalf("lacks %q: %+v", want, r)
		}
	}
}
