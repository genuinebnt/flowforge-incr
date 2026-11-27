// Package cli implements the flowforge command line.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/store/postgres"
	"flowforge/internal/workflow"
)

// DatabaseEnv names the variable holding the PostgreSQL connection URL.
const DatabaseEnv = "FLOWFORGE_DATABASE_URL"

const usage = `usage: flowforge <command>

Without a database:
  validate <file>            check a workflow definition
  order <file>               print a safe execution order, one task id per line

With a database (set ` + DatabaseEnv + `):
  workflow create <file>     store a definition as a new version
  workflow list              list stored workflows
  run <workflow-name>        start an execution and run it here
  execution list             list executions
  execution get <id>         show an execution and its tasks
`

// errUsage marks a bad command line, which gets the usage text instead of an
// error message.
var errUsage = errors.New("bad command line")

// errReported means the failure has already been described to the user.
var errReported = errors.New("failed")

type app struct {
	out, errOut io.Writer
	getenv      func(string) string
}

// Run executes one command and returns the process exit code: 0 on success and
// 1 otherwise. Results go to out and diagnostics to errOut.
func Run(ctx context.Context, args []string, out, errOut io.Writer, getenv func(string) string) int {
	buffered := bufio.NewWriter(out)
	a := &app{out: buffered, errOut: errOut, getenv: getenv}
	err := a.dispatch(ctx, args)
	if flushErr := buffered.Flush(); err == nil && flushErr != nil {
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
	// The leading words select the command; commands in the second group take
	// two words.
	if len(args) == 0 {
		return errUsage
	}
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
	none := func(f func() error) error {
		if len(rest) != 0 {
			return errUsage
		}
		return f()
	}
	withStore := func(f func(*postgres.Store) error) error {
		url := a.getenv(DatabaseEnv)
		if url == "" {
			return fmt.Errorf("%s is not set", DatabaseEnv)
		}
		store, err := postgres.Open(ctx, url)
		if err != nil {
			return err
		}
		defer store.Close()
		return f(store)
	}

	switch command {
	case "validate":
		return one(a.validate)
	case "order":
		return one(a.order)
	case "workflow create":
		return one(func(path string) error {
			// Reject a bad file before needing a database.
			w, err := load(path)
			if err != nil {
				return err
			}
			return withStore(func(s *postgres.Store) error { return a.createWorkflow(ctx, s, w) })
		})
	case "workflow list":
		return none(func() error {
			return withStore(func(s *postgres.Store) error { return a.listWorkflows(ctx, s) })
		})
	case "run":
		return one(func(name string) error {
			return withStore(func(s *postgres.Store) error {
				id, err := s.CreateExecution(ctx, name)
				if err != nil {
					return err
				}
				return a.execute(ctx, s, id)
			})
		})
	case "execution list":
		return none(func() error {
			return withStore(func(s *postgres.Store) error { return a.listExecutions(ctx, s) })
		})
	case "execution get":
		return one(func(id string) error {
			return withStore(func(s *postgres.Store) error { return a.showExecution(ctx, s, id) })
		})
	default:
		return errUsage
	}
}

func load(path string) (*workflow.Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read workflow: %w", err)
	}
	return workflow.Parse(data)
}

func (a *app) validate(path string) error {
	w, err := load(path)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "ok: %d tasks\n", len(w.Order()))
	return nil
}

func (a *app) order(path string) error {
	w, err := load(path)
	if err != nil {
		return err
	}
	for _, t := range w.Order() {
		fmt.Fprintln(a.out, t.ID)
	}
	return nil
}

func (a *app) createWorkflow(ctx context.Context, s *postgres.Store, w *workflow.Workflow) error {
	v, created, err := s.SaveWorkflow(ctx, w)
	if err != nil {
		return err
	}
	verb := "unchanged"
	if created {
		verb = "created"
	}
	fmt.Fprintf(a.out, "%s %s version %d (%d tasks)\n", verb, v.Name, v.Version, v.Tasks)
	return nil
}

func (a *app) listWorkflows(ctx context.Context, s *postgres.Store) error {
	versions, err := s.Workflows(ctx)
	if err != nil {
		return err
	}
	t := a.table("NAME\tVERSION\tTASKS\tCREATED")
	for _, v := range versions {
		fmt.Fprintf(t, "%s\t%d\t%d\t%s\n", v.Name, v.Version, v.Tasks, stamp(v.CreatedAt))
	}
	return t.Flush()
}

func (a *app) listExecutions(ctx context.Context, s *postgres.Store) error {
	executions, err := s.Executions(ctx)
	if err != nil {
		return err
	}
	t := a.table("ID\tWORKFLOW\tVERSION\tSTATUS\tCREATED")
	for _, e := range executions {
		fmt.Fprintf(t, "%s\t%s\t%d\t%s\t%s\n", e.ID, e.Workflow, e.Version, e.Status, stamp(e.CreatedAt))
	}
	return t.Flush()
}

func (a *app) showExecution(ctx context.Context, s *postgres.Store, id string) error {
	e, err := s.Execution(ctx, id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "id:       %s\nworkflow: %s (version %d)\nstatus:   %s\ncreated:  %s\n",
		e.ID, e.Workflow, e.Version, e.Status, stamp(e.CreatedAt))
	if e.StartedAt != nil {
		fmt.Fprintf(a.out, "started:  %s\n", stamp(*e.StartedAt))
	}
	if e.FinishedAt != nil {
		fmt.Fprintf(a.out, "finished: %s\n", stamp(*e.FinishedAt))
	}
	fmt.Fprintln(a.out)
	t := a.table("TASK\tSTATUS\tATTEMPTS\tERROR")
	for _, task := range e.Tasks {
		reason := strings.ReplaceAll(task.Error, "\n", " ")
		fmt.Fprintf(t, "%s\t%s\t%d\t%s\n", task.Task.ID, task.Status, task.Attempts, reason)
	}
	return t.Flush()
}

// execute runs one new execution, printing progress as it is saved.
func (a *app) execute(ctx context.Context, s *postgres.Store, id string) error {
	// Printed and flushed first, so the id is known if this process dies.
	a.printf("execution %s\n", id)
	executor := &engine.Executor{
		Store:  s,
		Runner: engine.Sleeper,
		Observe: func(ev engine.Event) {
			if ev.Error != "" {
				a.printf("task %s %s: %s\n", ev.TaskID, ev.Status, ev.Error)
				return
			}
			a.printf("task %s %s\n", ev.TaskID, ev.Status)
		},
	}
	status, err := executor.Execute(ctx, id)
	if err != nil {
		return err
	}
	a.printf("execution %s %s\n", id, status)
	if status != engine.Succeeded {
		return errReported
	}
	return nil
}

// printf writes progress immediately. A write error is sticky in the buffered
// writer and is reported by the final flush.
func (a *app) printf(format string, args ...any) {
	fmt.Fprintf(a.out, format, args...)
	if f, ok := a.out.(interface{ Flush() error }); ok {
		_ = f.Flush()
	}
}

func (a *app) table(header string) *tabwriter.Writer {
	t := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(t, header)
	return t
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }
