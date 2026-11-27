// Package api serves the public HTTP API.
//
// A handler does four things: read the request, call the store, turn the result
// into an API type and write it. Business rules live elsewhere.
package api

import (
	"context"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"flowforge/internal/apitypes"
	"flowforge/internal/engine"
	"flowforge/internal/store/postgres"
	"flowforge/internal/workflow"
)

// maxBodyBytes bounds a request body. Without a limit, one huge request could
// use all the server's memory.
const maxBodyBytes = 4 << 20

// Store is what the handlers need from storage. Declaring it here lists the
// dependency exactly, and lets tests supply their own.
type Store interface {
	SaveWorkflow(ctx context.Context, w *workflow.Workflow) (postgres.WorkflowVersion, bool, error)
	Workflow(ctx context.Context, name string) (postgres.StoredWorkflow, error)
	Workflows(ctx context.Context) ([]postgres.WorkflowVersion, error)
	CreateExecution(ctx context.Context, workflowName string) (string, error)
	Execution(ctx context.Context, id string) (engine.Execution, error)
	Executions(ctx context.Context, unfinishedOnly bool) ([]engine.Execution, error)
	Ping(ctx context.Context) error
}

// Server holds what handlers share. It is safe for concurrent use: net/http
// runs every request on its own goroutine.
//
// Port note: shared handler state is where Rust web frameworks ask you to think
// about Send, Sync and Arc.
type Server struct {
	Store Store
	Log   *slog.Logger
	// Wake, if set, is called after new work has been created.
	Wake func()
}

// Handler builds the routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	// Liveness says the process works. Readiness says it can serve traffic now.
	// A load balancer uses the second; a restart policy uses the first.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /readyz", s.ready)

	mux.HandleFunc("POST /v1/workflows", s.createWorkflow)
	mux.HandleFunc("GET /v1/workflows", s.listWorkflows)
	mux.HandleFunc("GET /v1/workflows/{id}", s.getWorkflow)

	mux.HandleFunc("POST /v1/workflows/{id}/executions", s.createExecution)
	mux.HandleFunc("GET /v1/executions", s.listExecutions)
	mux.HandleFunc("GET /v1/executions/{id}", s.getExecution)
	mux.HandleFunc("GET /v1/executions/{id}/tasks", s.listTasks)

	return jsonRouteErrors(mux)
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.Ping(r.Context()); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) createWorkflow(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(w, r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// The same parser as the command line: one definition of "valid".
	compiled, err := workflow.Parse(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	version, created, err := s.Store.SaveWorkflow(r.Context(), compiled)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	status := http.StatusOK // identical to the latest version: nothing changed
	if created {
		status = http.StatusCreated
		w.Header().Set("Location", "/v1/workflows/"+pathEscape(version.Name))
	}
	s.reply(w, r, status, summary(version))
}

func (s *Server) listWorkflows(w http.ResponseWriter, r *http.Request) {
	versions, err := s.Store.Workflows(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// Start non-nil: an empty list must be [] in JSON, not null.
	list := apitypes.WorkflowList{Items: []apitypes.WorkflowSummary{}}
	for _, v := range versions {
		list.Items = append(list.Items, summary(v))
	}
	s.reply(w, r, http.StatusOK, list)
}

func (s *Server) getWorkflow(w http.ResponseWriter, r *http.Request) {
	stored, err := s.Store.Workflow(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.reply(w, r, http.StatusOK, apitypes.Workflow{
		WorkflowSummary: summary(stored.WorkflowVersion),
		Definition:      stored.Definition,
	})
}

func summary(v postgres.WorkflowVersion) apitypes.WorkflowSummary {
	return apitypes.WorkflowSummary{ID: v.Name, Version: v.Version, TaskCount: v.Tasks, CreatedAt: v.CreatedAt}
}

// readBody reads a JSON request body, enforcing the content type and size.
func readBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" {
		return nil, errUnsupportedMedia
	}
	return io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
}
