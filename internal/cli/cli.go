// Package cli implements the flowforge command line.
//
// It checks files locally and does everything else through the public API.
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

	"flowforge/internal/client"
	"flowforge/internal/workflow"
)

// APIEnv names the variable holding the server's address.
const APIEnv = "FLOWFORGE_API_URL"

const defaultAPI = "http://127.0.0.1:8080"

const usage = `usage: flowforge <command>

Without a server:
  validate <file>            check a workflow definition
  order <file>               print a safe execution order, one task id per line

Against a server (` + APIEnv + `, default ` + defaultAPI + `):
  workflow create <file>     upload a definition
  workflow list              list workflows
  workflow get <id>          show a workflow
  run <workflow> [--wait]    start an execution, optionally following it
  execution list             list executions
  execution get <id>         show an execution and its tasks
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
	// pollInterval is how often --wait asks for news.
	pollInterval time.Duration
}

// Run executes one command and returns the process exit code: 0 on success and
// 1 otherwise. Results go to out and diagnostics to errOut.
func Run(ctx context.Context, args []string, out, errOut io.Writer, getenv func(string) string) int {
	a := &app{out: bufio.NewWriter(out), errOut: errOut, getenv: getenv, pollInterval: 200 * time.Millisecond}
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
		return f(c)
	}

	switch command {
	case "validate":
		return one(a.validate)
	case "order":
		return one(a.order)
	case "workflow create":
		return one(func(path string) error {
			return remote(func(c *client.Client) error { return a.createWorkflow(ctx, c, path) })
		})
	case "workflow list":
		if len(rest) != 0 {
			return errUsage
		}
		return remote(func(c *client.Client) error { return a.listWorkflows(ctx, c) })
	case "workflow get":
		return one(func(id string) error {
			return remote(func(c *client.Client) error { return a.showWorkflow(ctx, c, id) })
		})
	case "run":
		wait := len(rest) == 2 && rest[1] == "--wait"
		if wait {
			rest = rest[:1]
		}
		return one(func(id string) error {
			return remote(func(c *client.Client) error { return a.start(ctx, c, id, wait) })
		})
	case "execution list":
		if len(rest) != 0 {
			return errUsage
		}
		return remote(func(c *client.Client) error { return a.listExecutions(ctx, c) })
	case "execution get":
		return one(func(id string) error {
			return remote(func(c *client.Client) error { return a.showExecution(ctx, c, id) })
		})
	default:
		return errUsage
	}
}

// load reads and validates a workflow file.
func load(path string) ([]byte, *workflow.Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read workflow: %w", err)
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
	w, created, err := c.SaveWorkflow(ctx, data)
	if err != nil {
		return err
	}
	verb := "unchanged"
	if created {
		verb = "created"
	}
	fmt.Fprintf(a.out, "%s %s version %d (%d tasks)\n", verb, w.ID, w.Version, w.TaskCount)
	return nil
}

func (a *app) listWorkflows(ctx context.Context, c *client.Client) error {
	list, err := c.Workflows(ctx)
	if err != nil {
		return err
	}
	t := a.table("ID\tVERSION\tTASKS\tCREATED")
	for _, w := range list.Items {
		fmt.Fprintf(t, "%s\t%d\t%d\t%s\n", w.ID, w.Version, w.TaskCount, stamp(w.CreatedAt))
	}
	return t.Flush()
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

func (a *app) listExecutions(ctx context.Context, c *client.Client) error {
	list, err := c.Executions(ctx)
	if err != nil {
		return err
	}
	t := a.table("ID\tWORKFLOW\tVERSION\tSTATUS\tCREATED")
	for _, e := range list.Items {
		fmt.Fprintf(t, "%s\t%s\t%d\t%s\t%s\n", e.ID, e.WorkflowID, e.WorkflowVersion, e.Status, stamp(e.CreatedAt))
	}
	return t.Flush()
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

func (a *app) start(ctx context.Context, c *client.Client, workflowID string, wait bool) error {
	e, err := c.StartExecution(ctx, workflowID)
	if err != nil {
		return err
	}
	a.printf("execution %s\n", e.ID)
	if !wait {
		return nil
	}
	return a.follow(ctx, c, e.ID)
}

// follow polls an execution and prints each task status change until it ends.
//
// Polling is crude: it can miss a change that comes and goes between two polls,
// and it asks even when nothing happens. Step 31 replaces it with a stream.
//
// Interrupting only stops watching. The execution belongs to the server.
func (a *app) follow(ctx context.Context, c *client.Client, id string) error {
	seen := map[string]string{}
	ticker := time.NewTicker(a.pollInterval)
	defer ticker.Stop()
	for {
		e, err := c.Execution(ctx, id)
		switch {
		case ctx.Err() != nil:
			fmt.Fprintf(a.errOut, "stopped watching; execution %s continues on the server\n", id)
			return errReported
		case client.IsRetryable(err):
			// The server may be restarting. Keep watching.
		case err != nil:
			return err
		default:
			for _, task := range e.Tasks {
				if task.Status != seen[task.ID] && task.Status != "pending" {
					a.printf("task %s %s\n", task.ID, task.Status)
				}
				seen[task.ID] = task.Status
			}
			if e.Status != "pending" && e.Status != "running" {
				a.printf("execution %s %s\n", id, e.Status)
				if e.Status != "succeeded" {
					return errReported
				}
				return nil
			}
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
		}
	}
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
