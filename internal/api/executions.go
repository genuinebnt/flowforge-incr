package api

import (
	"net/http"

	"flowforge/internal/apitypes"
	"flowforge/internal/auth"
	"flowforge/internal/engine"
	"flowforge/internal/store/postgres"
)

// createExecution only records the request. The answer is 202 Accepted: the
// work happens later, in the dispatcher. A request must never stay open for as
// long as a workflow runs.
func (s *Server) createExecution(w http.ResponseWriter, r *http.Request) {
	key, err := idempotencyKey(r, auth.From(r.Context()).Name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, replayed, err := s.Store.CreateExecution(r.Context(), r.PathValue("id"), key)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if replayed {
		w.Header().Set("Idempotent-Replayed", "true")
	}
	if s.Wake != nil {
		s.Wake()
	}
	w.Header().Set("Location", "/v1/executions/"+pathEscape(id))
	s.respondExecution(w, r, http.StatusAccepted, id)
}

// cancelExecution answers 202: the request is recorded, and the execution's
// owner acts on it shortly. Asking twice is fine. Cancelling something that
// already succeeded or failed is a 409.
func (s *Server) cancelExecution(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.Store.RequestCancel(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	if s.Wake != nil {
		s.Wake()
	}
	s.respondExecution(w, r, http.StatusAccepted, id)
}

func (s *Server) getExecution(w http.ResponseWriter, r *http.Request) {
	s.respondExecution(w, r, http.StatusOK, r.PathValue("id"))
}

func (s *Server) respondExecution(w http.ResponseWriter, r *http.Request, status int, id string) {
	exec, err := s.Store.Execution(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.reply(w, r, status, apitypes.Execution{ExecutionSummary: executionSummary(exec), Tasks: tasks(exec)})
}

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	exec, err := s.Store.Execution(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.reply(w, r, http.StatusOK, apitypes.TaskList{Items: tasks(exec)})
}

// listExecutions returns newest first, filtered by ?workflow= and ?status=.
func (s *Server) listExecutions(w http.ResponseWriter, r *http.Request) {
	p, err := readPage(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	filter := postgres.ExecutionFilter{
		Workflow: r.URL.Query().Get("workflow"),
		Status:   engine.Status(r.URL.Query().Get("status")),
		Before:   p.after,
		Limit:    p.limit + 1,
	}
	switch filter.Status {
	case "", engine.Pending, engine.Running, engine.Succeeded, engine.Failed, engine.Cancelled:
	default:
		// An unknown filter must be an error. Answering with an empty list would
		// look like "nothing matches".
		s.fail(w, r, badRequest("unknown status %q", filter.Status))
		return
	}
	executions, err := s.Store.Executions(r.Context(), filter)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	list := apitypes.ExecutionList{Items: []apitypes.ExecutionSummary{}}
	executions, list.NextCursor = cut(executions, p.limit, func(e engine.Execution) string { return e.ID })
	for _, e := range executions {
		list.Items = append(list.Items, executionSummary(e))
	}
	s.reply(w, r, http.StatusOK, list)
}

func executionSummary(e engine.Execution) apitypes.ExecutionSummary {
	return apitypes.ExecutionSummary{
		ID: e.ID, WorkflowID: e.Workflow, WorkflowVersion: e.Version, Status: string(e.Status),
		CancelRequested: e.CancelRequested,
		CreatedAt:       e.CreatedAt, StartedAt: e.StartedAt, FinishedAt: e.FinishedAt,
	}
}

func tasks(e engine.Execution) []apitypes.Task {
	out := make([]apitypes.Task, len(e.Tasks))
	for i, t := range e.Tasks {
		deps := t.Task.DependsOn
		if deps == nil {
			deps = []string{}
		}
		out[i] = apitypes.Task{
			ID: t.Task.ID, Status: string(t.Status), Attempts: t.Attempts,
			DurationMS: t.Task.DurationMS, TimeoutMS: t.Task.TimeoutMS, Weight: t.Task.Units(),
			MaxAttempts: t.Task.Attempts(), RetryInMS: t.RetryIn.Milliseconds(), DependsOn: deps, Error: t.Error,
		}
	}
	return out
}
