// Package cli implements the flowforge command line.
//
// It checks files locally and does everything else through the public API.
package cli

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"flowforge/internal/client"
	"flowforge/internal/dsl"
	"flowforge/internal/event"
	"flowforge/internal/workflow"
)

// APIEnv names the variable holding the server's address.
const APIEnv = "FLOWFORGE_API_URL"

const defaultAPI = "http://127.0.0.1:8080"

const usage = `usage: flowforge <command>

Without a server:
  validate <file>            check a workflow definition
  order <file>               print a safe execution order, one task id per line
  compile <file.flow>        print the JSON a program describes
  disassemble <file.flow>    print a program's bytecode

A <file> is JSON, or a program if its name ends in .flow.

Against a server (` + APIEnv + `, default ` + defaultAPI + `):
  workflow create <file>     upload a new workflow
  workflow update <file> --version N
                             replace version N of a workflow
  workflow list              list workflows
  workflow get <id>          show a workflow
  workflow analyze <id>      show the critical path and each task's slack
  workflow impact <id> --task T [--delay-ms N]
                             show what depends on a task, and what a delay costs
  run <workflow> [--wait] [--idempotency-key KEY]
                             start an execution, optionally following it
  execution list [--workflow ID] [--status STATUS]
                             list executions, newest first
  execution get <id>         show an execution and its tasks
  execution watch <id>       follow an execution's events until it ends
  execution explain <id>     say why each task is ready, blocked or done
  execution cancel <id>      ask for an execution to be cancelled

Set FLOWFORGE_TOKEN to authenticate.
`

// errUsage marks a bad command line, which gets the usage text instead of an
// error message.
var errUsage = errors.New("bad command line")

// errReported means the failure has already been described to the user.
var errReported = errors.New("failed")

type app struct {
	out    *bufio.Writer
	errOut io.Writer
	getenv func(string) string
}

// Run executes one command and returns the process exit code: 0 on success and
// 1 otherwise. Results go to out and diagnostics to errOut.
func Run(ctx context.Context, args []string, out, errOut io.Writer, getenv func(string) string) int {
	a := &app{out: bufio.NewWriter(out), errOut: errOut, getenv: getenv}
	err := a.dispatch(ctx, args)
	if flushErr := a.out.Flush(); err == nil && flushErr != nil {
		err = fmt.Errorf("write output: %w", flushErr)
	}
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		fmt.Fprint(errOut, usage)
	case !errors.Is(err, errReported):
		fmt.Fprintln(errOut, "error:", err)
	}
	return 1
}

func (a *app) dispatch(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	// Some commands are two words, such as "workflow create".
	command, rest := args[0], args[1:]
	if (command == "workflow" || command == "execution") && len(rest) > 0 {
		command, rest = command+" "+rest[0], rest[1:]
	}

	one := func(f func(string) error) error {
		if len(rest) != 1 {
			return errUsage
		}
		return f(rest[0])
	}
	// remote runs f with a client for the configured server.
	remote := func(f func(*client.Client) error) error {
		address := a.getenv(APIEnv)
		if address == "" {
			address = defaultAPI
		}
		c, err := client.New(address)
		if err != nil {
			return err
		}
		// Read from the environment, not a flag: arguments are visible to other
		// users of the machine and end up in shell history.
		c.Token = a.getenv("FLOWFORGE_TOKEN")
		return f(c)
	}

	switch command {
	case "validate":
		return one(a.validate)
	case "order":
		return one(a.order)
	case "disassemble":
		return one(func(path string) error {
			source, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read program: %w", err)
			}
			chunk, err := dsl.CompileBytecode(string(source))
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			fmt.Fprint(a.out, chunk.Disassemble())
			return nil
		})
	case "compile":
		return one(func(path string) error {
			data, _, err := load(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(a.out, "%s\n", data)
			return nil
		})
	case "workflow create":
		return one(func(path string) error {
			return remote(func(c *client.Client) error { return a.createWorkflow(ctx, c, path) })
		})
	case "workflow update":
		flags := newFlags()
		version := flags.Int("version", 0, "")
		path, err := fileAndFlags(flags, rest)
		if err != nil || *version < 1 {
			return errUsage
		}
		return remote(func(c *client.Client) error { return a.updateWorkflow(ctx, c, path, *version) })
	case "workflow list":
		if len(rest) != 0 {
			return errUsage
		}
		return remote(func(c *client.Client) error { return a.listWorkflows(ctx, c) })
	case "workflow get":
		return one(func(id string) error {
			return remote(func(c *client.Client) error { return a.showWorkflow(ctx, c, id) })
		})
	case "workflow analyze":
		return one(func(id string) error {
			return remote(func(c *client.Client) error { return a.analyze(ctx, c, id) })
		})
	case "workflow impact":
		flags := newFlags()
		task := flags.String("task", "", "")
		delay := flags.Uint64("delay-ms", 0, "")
		id, err := fileAndFlags(flags, rest)
		if err != nil || *task == "" {
			return errUsage
		}
		return remote(func(c *client.Client) error {
			r, err := c.Impact(ctx, id, *task, *delay)
			if err != nil {
				return err
			}
			fmt.Fprintf(a.out, "direct dependents: %s\nall downstream:    %s\nslack:             %d ms\n",
				strings.Join(r.Direct, ", "), strings.Join(r.Downstream, ", "), r.SlackMS)
			if r.DelayMS > 0 {
				fmt.Fprintf(a.out, "a %d ms delay makes the workflow %d ms longer\n", r.DelayMS, r.MakespanIncreaseMS)
			}
			return nil
		})
	case "run":
		flags := newFlags()
		wait := flags.Bool("wait", false, "")
		key := flags.String("idempotency-key", "", "")
		id, err := fileAndFlags(flags, rest)
		if err != nil {
			return err
		}
		return remote(func(c *client.Client) error { return a.start(ctx, c, id, *key, *wait) })
	case "execution list":
		flags := newFlags()
		workflowID := flags.String("workflow", "", "")
		status := flags.String("status", "", "")
		if err := flags.Parse(rest); err != nil || flags.NArg() != 0 {
			return errUsage
		}
		return remote(func(c *client.Client) error {
			return a.listExecutions(ctx, c, *workflowID, *status)
		})
	case "execution cancel":
		return one(func(id string) error {
			return remote(func(c *client.Client) error {
				if _, err := c.CancelExecution(ctx, id); err != nil {
					return err
				}
				fmt.Fprintf(a.out, "cancellation requested for %s\n", id)
				return nil
			})
		})
	case "execution explain":
		return one(func(id string) error {
			return remote(func(c *client.Client) error {
				e, err := c.Explain(ctx, id)
				if err != nil {
					return err
				}
				t := a.table("TASK\tSTATE\tREASON")
				for _, item := range e.Items {
					fmt.Fprintf(t, "%s\t%s\t%s\n", item.TaskID, item.State, item.Reason)
				}
				return t.Flush()
			})
		})
	case "execution watch":
		return one(func(id string) error {
			return remote(func(c *client.Client) error { return a.follow(ctx, c, id) })
		})
	case "execution get":
		return one(func(id string) error {
			return remote(func(c *client.Client) error { return a.showExecution(ctx, c, id) })
		})
	default:
		return errUsage
	}
}

// newFlags returns a flag set that reports problems to us instead of printing
// or exiting by itself.
func newFlags() *flag.FlagSet {
	flags := flag.NewFlagSet("", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

// fileAndFlags parses "<file> --flag value". Go's flag package stops at the
// first argument that is not a flag, so the leading one is taken off first.
func fileAndFlags(flags *flag.FlagSet, args []string) (string, error) {
	if len(args) == 0 {
		return "", errUsage
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		return "", errUsage
	}
	return args[0], nil
}

// load reads a workflow file, JSON or a .flow program, and validates it. The
// returned bytes are the JSON to upload.
//
// A program is run HERE, on the user's machine. The server only ever receives
// the resulting JSON, so it never executes anyone's code.
func load(path string) ([]byte, *workflow.Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read workflow: %w", err)
	}
	if strings.HasSuffix(path, ".flow") {
		w, err := dsl.Compile(string(data))
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		compiled, err := json.Marshal(w.Definition())
		return compiled, w, err
	}
	w, err := workflow.Parse(data)
	return data, w, err
}

func (a *app) validate(path string) error {
	_, w, err := load(path)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "ok: %d tasks\n", len(w.Order()))
	return nil
}

func (a *app) order(path string) error {
	_, w, err := load(path)
	if err != nil {
		return err
	}
	for _, t := range w.Order() {
		fmt.Fprintln(a.out, t.ID)
	}
	return nil
}

func (a *app) createWorkflow(ctx context.Context, c *client.Client, path string) error {
	// Checking locally gives a fast, offline answer. The server checks again,
	// because it cannot trust any client.
	data, _, err := load(path)
	if err != nil {
		return err
	}
	w, err := c.CreateWorkflow(ctx, data)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "created %s version %d (%d tasks)\n", w.ID, w.Version, w.TaskCount)
	return nil
}

func (a *app) updateWorkflow(ctx context.Context, c *client.Client, path string, version int) error {
	data, compiled, err := load(path)
	if err != nil {
		return err
	}
	w, err := c.UpdateWorkflow(ctx, compiled.Name(), version, data)
	if err != nil {
		return err
	}
	verb := "updated"
	if w.Version == version {
		verb = "unchanged"
	}
	fmt.Fprintf(a.out, "%s %s version %d (%d tasks)\n", verb, w.ID, w.Version, w.TaskCount)
	return nil
}

func (a *app) listWorkflows(ctx context.Context, c *client.Client) error {
	t := a.table("ID\tVERSION\tTASKS\tCREATED")
	for cursor := ""; ; {
		list, err := c.Workflows(ctx, cursor)
		if err != nil {
			return err
		}
		for _, w := range list.Items {
			fmt.Fprintf(t, "%s\t%d\t%d\t%s\n", w.ID, w.Version, w.TaskCount, stamp(w.CreatedAt))
		}
		if cursor = list.NextCursor; cursor == "" {
			return t.Flush()
		}
	}
}

func (a *app) showWorkflow(ctx context.Context, c *client.Client, id string) error {
	w, err := c.Workflow(ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "id:      %s\nversion: %d\n\n", w.ID, w.Version)
	t := a.table("TASK\tDURATION_MS\tDEPENDS ON")
	for _, task := range w.Definition.Tasks {
		fmt.Fprintf(t, "%s\t%d\t%s\n", task.ID, task.DurationMS, strings.Join(task.DependsOn, ", "))
	}
	return t.Flush()
}

func (a *app) analyze(ctx context.Context, c *client.Client, id string) error {
	r, err := c.Analysis(ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "shortest possible run: %d ms (total work %d ms)\ncritical path: %s\n\n",
		r.MakespanMS, r.TotalWorkMS, strings.Join(r.CriticalPath, " -> "))
	t := a.table("TASK\tEARLIEST_START\tLATEST_START\tSLACK")
	for _, task := range r.Tasks {
		fmt.Fprintf(t, "%s\t%d\t%d\t%d\n", task.ID, task.EarliestStartMS, task.LatestStartMS, task.SlackMS)
	}
	return t.Flush()
}

func (a *app) listExecutions(ctx context.Context, c *client.Client, workflowID, status string) error {
	t := a.table("ID\tWORKFLOW\tVERSION\tSTATUS\tCREATED")
	for cursor := ""; ; {
		list, err := c.Executions(ctx, workflowID, status, cursor)
		if err != nil {
			return err
		}
		for _, e := range list.Items {
			fmt.Fprintf(t, "%s\t%s\t%d\t%s\t%s\n", e.ID, e.WorkflowID, e.WorkflowVersion, e.Status, stamp(e.CreatedAt))
		}
		if cursor = list.NextCursor; cursor == "" {
			return t.Flush()
		}
	}
}

func (a *app) showExecution(ctx context.Context, c *client.Client, id string) error {
	e, err := c.Execution(ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "id:       %s\nworkflow: %s (version %d)\nstatus:   %s\ncreated:  %s\n",
		e.ID, e.WorkflowID, e.WorkflowVersion, e.Status, stamp(e.CreatedAt))
	if e.FinishedAt != nil {
		fmt.Fprintf(a.out, "finished: %s\n", stamp(*e.FinishedAt))
	}
	fmt.Fprintln(a.out)
	t := a.table("TASK\tSTATUS\tATTEMPTS\tERROR")
	for _, task := range e.Tasks {
		fmt.Fprintf(t, "%s\t%s\t%d\t%s\n", task.ID, task.Status, task.Attempts,
			strings.ReplaceAll(task.Error, "\n", " "))
	}
	return t.Flush()
}

func (a *app) start(ctx context.Context, c *client.Client, workflowID, key string, wait bool) error {
	e, err := c.StartExecution(ctx, workflowID, key)
	if err != nil {
		return err
	}
	a.printf("execution %s\n", e.ID)
	if !wait {
		return nil
	}
	return a.follow(ctx, c, e.ID)
}

// follow streams an execution's events and prints each change until it ends.
//
// Interrupting only stops watching. The execution belongs to the server.
func (a *app) follow(ctx context.Context, c *client.Client, id string) error {
	var last event.Type
	err := c.Watch(ctx, id, 0, func(e event.Event) error {
		last = e.Type
		switch kind, what, _ := strings.Cut(string(e.Type), "."); {
		case e.Type.Final():
			a.printf("execution %s %s\n", id, what)
		case kind != "task":
		case e.Type == event.TaskStarted:
			a.printf("task %s running\n", e.TaskID)
		case e.Type == event.TaskRetryScheduled:
			a.printf("task %s will retry: %s\n", e.TaskID, e.Detail)
		case e.Detail != "":
			a.printf("task %s %s: %s\n", e.TaskID, what, e.Detail)
		default:
			a.printf("task %s %s\n", e.TaskID, what)
		}
		return nil
	})
	switch {
	case ctx.Err() != nil:
		fmt.Fprintf(a.errOut, "stopped watching; execution %s continues on the server\n", id)
		return errReported
	case err != nil:
		return err
	case last != event.ExecutionSucceeded:
		return errReported
	}
	return nil
}

// printf writes progress immediately. A write error is sticky in the buffered
// writer and is reported by the final flush.
func (a *app) printf(format string, args ...any) {
	fmt.Fprintf(a.out, format, args...)
	_ = a.out.Flush()
}

func (a *app) table(header string) *tabwriter.Writer {
	t := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(t, header)
	return t
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }
