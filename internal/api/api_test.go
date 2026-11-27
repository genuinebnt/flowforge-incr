package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"flowforge/internal/store/postgres"
)

// brokenStore fails every call with an error that must not reach a client.
type brokenStore struct{ Store }

var errSecret = errors.New("password authentication failed for user admin at 10.0.0.7")

func (brokenStore) Workflows(context.Context, string, int) ([]postgres.WorkflowVersion, error) {
	return nil, errSecret
}
func (brokenStore) Ping(context.Context) error { return errSecret }

func TestInternalErrorsAreNotLeaked(t *testing.T) {
	var logs strings.Builder
	server := &Server{Store: brokenStore{}, Log: slog.New(slog.NewTextHandler(&logs, nil))}

	for path, want := range map[string]int{"/v1/workflows": 500, "/readyz": 503, "/healthz": 204} {
		rec := httptest.NewRecorder()
		server.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		body, _ := io.ReadAll(rec.Body)
		if rec.Code != want || strings.Contains(string(body), "10.0.0.7") {
			t.Fatalf("%s: %d %s", path, rec.Code, body)
		}
	}
	if !strings.Contains(logs.String(), "10.0.0.7") {
		t.Fatal("the cause must still be logged for operators")
	}
}
