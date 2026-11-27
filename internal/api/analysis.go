package api

import (
	"net/http"

	"flowforge/internal/analysis"
	"flowforge/internal/apitypes"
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
