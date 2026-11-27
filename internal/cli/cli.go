// Package cli implements the flowforge command line.
package cli

import (
	"fmt"
	"io"
	"os"

	"flowforge/internal/workflow"
)

// Run executes one command and returns the process exit code.
//
// The two streams have different jobs. out carries results, which scripts may
// pipe into other programs. errOut carries diagnostics, which must never be
// mixed into that data.
func Run(args []string, out, errOut io.Writer) int {
	if len(args) != 2 || args[0] != "validate" {
		fmt.Fprintln(errOut, "usage: flowforge validate <file>")
		return 1
	}
	if err := validate(args[1], out); err != nil {
		fmt.Fprintln(errOut, "error:", err)
		return 1
	}
	return 0
}

// validate loads a workflow file and reports how many tasks it declares.
//
// Port note: Go returns errors as ordinary values and each call site checks
// them. Rust expresses the same flow with its own error type and operator.
func validate(path string, out io.Writer) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	def, err := workflow.Parse(data)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "ok: %d tasks\n", len(def.Tasks))
	return nil
}
