// Package cli implements the flowforge command line.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"flowforge/internal/workflow"
)

const usage = `usage: flowforge <command>

  validate <file>   check a workflow definition
`

// errUsage marks a bad command line, which gets the usage text instead of an
// error message.
var errUsage = errors.New("bad command line")

// Run executes one command and returns the process exit code: 0 on success and
// 1 otherwise.
//
// This is the only place that turns an error into an exit code. Everything
// below it just returns errors.
//
// The two streams have different jobs. out carries results, which scripts may
// pipe into other programs. errOut carries diagnostics, which must never be
// mixed into that data.
func Run(args []string, out, errOut io.Writer) int {
	switch err := dispatch(args, out); {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		fmt.Fprint(errOut, usage)
	default:
		fmt.Fprintln(errOut, "error:", err)
	}
	return 1
}

func dispatch(args []string, out io.Writer) error {
	if len(args) == 2 && args[0] == "validate" {
		return validate(args[1], out)
	}
	return errUsage
}

// validate loads a workflow file and reports how many tasks it declares.
//
// Port note: Go returns errors as ordinary values and each call site checks
// them. Rust expresses the same flow with its own error type and operator.
func validate(path string, out io.Writer) error {
	data, err := os.ReadFile(path)
	if err != nil {
		// The wrapped error already names the path.
		return fmt.Errorf("read workflow: %w", err)
	}
	def, err := workflow.Parse(data)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "ok: %d tasks\n", len(def.Tasks))
	return nil
}
