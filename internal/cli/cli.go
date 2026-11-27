// Package cli implements the flowforge command line.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"flowforge/internal/engine"
	"flowforge/internal/workflow"
)

const usage = `usage: flowforge <command>

  validate <file>   check a workflow definition
  order <file>      print a safe execution order, one task id per line
  run <file>        run a workflow, one task at a time
`

// errUsage marks a bad command line, which gets the usage text instead of an
// error message.
var errUsage = errors.New("bad command line")

// Run executes one command and returns the process exit code: 0 on success and
// 1 otherwise.
//
// This is the only place that turns an error into an exit code. Everything
// below it just returns errors.
func Run(ctx context.Context, args []string, out, errOut io.Writer) int {
	// Output is buffered: printing 20,000 lines with one system call each would
	// be slow. The price is that the buffer must be flushed, and a failure to
	// flush is a real error.
	//
	// Port note: Rust's standard output is line buffered. Check what that
	// costs for large output.
	buffered := bufio.NewWriter(out)
	err := dispatch(ctx, args, buffered)
	if flushErr := buffered.Flush(); err == nil && flushErr != nil {
		err = fmt.Errorf("write output: %w", flushErr)
	}
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		fmt.Fprint(errOut, usage)
	default:
		fmt.Fprintln(errOut, "error:", err)
	}
	return 1
}

func dispatch(ctx context.Context, args []string, out *bufio.Writer) error {
	if len(args) == 2 {
		switch args[0] {
		case "validate":
			return validate(args[1], out)
		case "order":
			return order(args[1], out)
		case "run":
			return runFile(ctx, args[1], out)
		}
	}
	return errUsage
}

// load reads and validates a workflow file.
func load(path string) (*workflow.Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// The wrapped error already names the path.
		return nil, fmt.Errorf("read workflow: %w", err)
	}
	return workflow.Parse(data)
}

func validate(path string, out io.Writer) error {
	w, err := load(path)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "ok: %d tasks\n", len(w.Order()))
	return nil
}

func order(path string, out io.Writer) error {
	// load rejects an invalid workflow, so a partial order is never printed.
	w, err := load(path)
	if err != nil {
		return err
	}
	for _, t := range w.Order() {
		fmt.Fprintln(out, t.ID)
	}
	return nil
}

// runFile executes a workflow file in this process. Nothing is saved: if the
// process stops, the progress is gone. The next steps fix that.
func runFile(ctx context.Context, path string, out *bufio.Writer) error {
	w, err := load(path)
	if err != nil {
		return err
	}
	executor := &engine.Executor{
		Runner: engine.Sleeper,
		Observe: func(ev engine.Event) {
			if ev.Error != "" {
				fmt.Fprintf(out, "task %s %s: %s\n", ev.TaskID, ev.Status, ev.Error)
			} else {
				fmt.Fprintf(out, "task %s %s\n", ev.TaskID, ev.Status)
			}
			// Progress must be visible while the run is still going. A write
			// error stays in the buffer and is reported by the final flush.
			_ = out.Flush()
		},
	}
	report, err := executor.Execute(ctx, w)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "workflow %s %s\n", w.Name(), report.Status)
	if report.Status != engine.Succeeded {
		return fmt.Errorf("workflow %s %s", w.Name(), report.Status)
	}
	return nil
}
