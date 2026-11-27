package api

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/url"

	"flowforge/internal/apitypes"
	"flowforge/internal/engine"
	"flowforge/internal/store/postgres"
	"flowforge/internal/workflow"
)

var errUnsupportedMedia = errors.New("the request body must be application/json")

func pathEscape(segment string) string { return url.PathEscape(segment) }

// reply writes a JSON response. The body is encoded before the status is sent,
// so an encoding failure can still become a 500.
func (s *Server) reply(w http.ResponseWriter, r *http.Request, status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		s.Log.ErrorContext(r.Context(), "encode response", "error", err)
		writeError(w, http.StatusInternalServerError, apitypes.CodeInternal, "internal error")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data) // the client may have gone away; nothing to do
}

// classify is the one table that turns errors into HTTP. It is the API's
// counterpart of the command line's single exit-code decision.
//
// 400 means the request could not be read. 422 means it was read, and its
// content is not acceptable.
func classify(err error) (status int, code, message string) {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return http.StatusRequestEntityTooLarge, apitypes.CodePayloadTooLarge, "the request body is too large"
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusServiceUnavailable, apitypes.CodeTimeout, "the request took too long"
	case errors.Is(err, errRateLimited):
		return http.StatusTooManyRequests, apitypes.CodeRateLimited, err.Error()
	case errors.Is(err, errUnauthenticated):
		return http.StatusUnauthorized, apitypes.CodeUnauthenticated, err.Error()
	case errors.Is(err, errForbidden):
		return http.StatusForbidden, apitypes.CodeForbidden, err.Error()
	case isType[*requestError](err):
		return http.StatusBadRequest, apitypes.CodeInvalidRequest, err.Error()
	case errors.Is(err, errVersionRequired):
		return http.StatusPreconditionRequired, apitypes.CodeVersionRequired, err.Error()
	case errors.Is(err, postgres.ErrVersionMismatch):
		return http.StatusPreconditionFailed, apitypes.CodeVersionMismatch, err.Error()
	case errors.Is(err, postgres.ErrKeyReused):
		return http.StatusUnprocessableEntity, apitypes.CodeKeyReused, err.Error()
	case errors.Is(err, postgres.ErrExists):
		return http.StatusConflict, apitypes.CodeAlreadyExists, err.Error()
	case errors.Is(err, errUnsupportedMedia):
		return http.StatusUnsupportedMediaType, apitypes.CodeUnsupportedMedia, err.Error()
	case isType[*workflow.InvalidError](err):
		return http.StatusBadRequest, apitypes.CodeInvalidWorkflow, err.Error()
	case isType[*workflow.DuplicateTaskError](err):
		return http.StatusUnprocessableEntity, apitypes.CodeDuplicateTask, err.Error()
	case isType[*workflow.UnknownDependencyError](err):
		return http.StatusUnprocessableEntity, apitypes.CodeUnknownDependency, err.Error()
	case isType[*workflow.CycleError](err):
		return http.StatusUnprocessableEntity, apitypes.CodeCycle, err.Error()
	case errors.Is(err, engine.ErrConflict):
		return http.StatusConflict, apitypes.CodeConflict, err.Error()
	case errors.Is(err, engine.ErrNotFound):
		return http.StatusNotFound, apitypes.CodeNotFound, err.Error()
	default:
		// Never show unknown errors to a caller: they can reveal table names,
		// queries or addresses.
		return http.StatusInternalServerError, apitypes.CodeInternal, "internal error"
	}
}

func isType[E error](err error) bool {
	_, ok := errors.AsType[E](err)
	return ok
}

// fail reports err to the caller, and logs it if it is our fault.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := classify(err)
	if status >= 500 {
		s.Log.ErrorContext(r.Context(), "request failed", "request_id", RequestID(r.Context()), "method", r.Method, "path", r.URL.Path, "error", err)
	}
	writeError(w, status, code, message)
}

// writeError takes the request id from the response headers, where the outer
// middleware has already put it.
func writeError(w http.ResponseWriter, status int, code, message string) {
	data, _ := json.Marshal(apitypes.ErrorBody{Error: apitypes.Error{
		Code: code, Message: message, RequestID: w.Header().Get(RequestIDHeader),
	}})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

// jsonRouteErrors gives the router's own 404 and 405 answers the same JSON
// shape as every other error, instead of plain text.
func jsonRouteErrors(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r) // ServeHTTP, not handler: it fills in path values
			return
		}
		probe := &statusProbe{header: http.Header{}}
		handler.ServeHTTP(probe, r)
		if probe.status == http.StatusMethodNotAllowed {
			w.Header().Set("Allow", probe.header.Get("Allow"))
			writeError(w, probe.status, apitypes.CodeMethodNotAllowed, "method not allowed")
			return
		}
		writeError(w, http.StatusNotFound, apitypes.CodeNotFound, "no such route")
	})
}

// statusProbe records what a handler would answer, without sending it.
type statusProbe struct {
	header http.Header
	status int
}

func (p *statusProbe) Header() http.Header         { return p.header }
func (p *statusProbe) WriteHeader(status int)      { p.status = status }
func (p *statusProbe) Write(b []byte) (int, error) { return len(b), nil }
