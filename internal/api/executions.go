package api

import (
	"net/http"

	"flowforge/internal/apitypes"
	"flowforge/internal/engine"
)

// createExecution only records the request. The answer is 202 Accepted: the
// work happens later, in the dispatcher. A request must never stay open for as
// long as a workflow runs.
func (s *Server) createExecution(w http.ResponseWriter, r *http.Request) {
	id, err := s.Store.CreateExecution(r.Context(), r.PathValue("id"))
	if err != nil {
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
	if status == http.StatusAccepted {
		w.Header().Set("Location", "/v1/executions/"+pathEscape(id))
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

func (s *Server) listExecutions(w http.ResponseWriter, r *http.Request) {
	executions, err := s.Store.Executions(r.Context(), false)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	list := apitypes.ExecutionList{Items: []apitypes.ExecutionSummary{}}
	for _, e := range executions {
		list.Items = append(list.Items, executionSummary(e))
	}
	s.reply(w, r, http.StatusOK, list)
}

func executionSummary(e engine.Execution) apitypes.ExecutionSummary {
	return apitypes.ExecutionSummary{
		ID: e.ID, WorkflowID: e.Workflow, WorkflowVersion: e.Version, Status: string(e.Status),
		CreatedAt: e.CreatedAt, StartedAt: e.StartedAt, FinishedAt: e.FinishedAt,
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
			DurationMS: t.Task.DurationMS, DependsOn: deps, Error: t.Error,
		}
	}
	return out
}
