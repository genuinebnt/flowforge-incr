package api

import (
	"fmt"
	"net/http"
	"strconv"

	"flowforge/internal/analysis"
	"flowforge/internal/apitypes"
	"flowforge/internal/engine"
	"flowforge/internal/store/postgres"
	"flowforge/internal/workflow"
)

func (s *Server) analyzeWorkflow(w http.ResponseWriter, r *http.Request) {
	compiled, stored, err := s.compiled(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	report := analysis.Analyze(compiled.Order())
	out := apitypes.Analysis{
		WorkflowID: stored.Name, WorkflowVersion: stored.Version,
		MakespanMS: report.Makespan, TotalWorkMS: report.TotalWork,
		CriticalPath: append([]string{}, report.CriticalPath...),
		Tasks:        []apitypes.TaskTiming{},
	}
	for _, t := range report.Tasks {
		out.Tasks = append(out.Tasks, apitypes.TaskTiming{
			ID: t.ID, EarliestStartMS: t.EarliestStart, EarliestFinishMS: t.EarliestFinish,
			LatestStartMS: t.LatestStart, SlackMS: t.Slack, RemainingMS: t.Remaining, Critical: t.Critical(),
		})
	}
	s.reply(w, r, http.StatusOK, out)
}

type storedVersion = postgres.WorkflowVersion

// compiled loads the latest version of the workflow named in the URL.
func (s *Server) compiled(r *http.Request) (*workflow.Workflow, storedVersion, error) {
	stored, err := s.Store.Workflow(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, storedVersion{}, err
	}
	compiled, err := workflow.Compile(stored.Definition)
	if err != nil {
		return nil, storedVersion{}, err
	}
	return compiled, stored.WorkflowVersion, nil
}

func (s *Server) explainExecution(w http.ResponseWriter, r *http.Request) {
	exec, err := s.Store.Execution(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	policy := s.Policy
	if policy.Score == nil {
		policy = analysis.InOrder
	}
	limit := s.MaxParallel
	if limit <= 0 {
		limit = engine.DefaultParallelism
	}
	progress := make([]analysis.Progress, len(exec.Tasks))
	for i, t := range exec.Tasks {
		progress[i] = analysis.Progress{Task: t.Task, Status: string(t.Status), Attempts: t.Attempts, RetryInMS: t.RetryIn.Milliseconds()}
	}
	out := apitypes.Explanations{Policy: policy.Name, Items: []apitypes.Explanation{}}
	for _, e := range analysis.Explain(progress, policy, limit) {
		out.Items = append(out.Items, apitypes.Explanation{
			TaskID: e.ID, Status: e.Status, State: e.State, Reason: e.Reason,
			BlockedBy: e.BlockedBy, Rank: e.Rank, Priority: e.Priority,
		})
	}
	s.reply(w, r, http.StatusOK, out)
}

// taskImpact takes the task as a query parameter, because a task id may contain
// any character, including "/".
func (s *Server) taskImpact(w http.ResponseWriter, r *http.Request) {
	var delay uint64
	if raw := r.URL.Query().Get("delay_ms"); raw != "" {
		parsed, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || parsed > workflow.MaxDurationMS {
			s.fail(w, r, badRequest("delay_ms must be a whole number of milliseconds"))
			return
		}
		delay = parsed
	}
	compiled, _, err := s.compiled(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	task := r.URL.Query().Get("task")
	impact, ok := analysis.Downstream(compiled.Order(), task, delay)
	if !ok {
		s.fail(w, r, fmt.Errorf("task %q %w", task, engine.ErrNotFound))
		return
	}
	s.reply(w, r, http.StatusOK, apitypes.Impact{
		TaskID: impact.TaskID, Direct: append([]string{}, impact.Direct...),
		Downstream: append([]string{}, impact.Downstream...), SlackMS: impact.SlackMS,
		DelayMS: impact.DelayMS, MakespanIncreaseMS: impact.MakespanIncreaseMS,
	})
}
