package e2e

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

func TestOptimisticConcurrency(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	v1, v2 := newSpec(newTask("a")).json(t), newSpec(newTask("b")).json(t)
	put := func(body string, headers ...string) response {
		return s.send("PUT", "/v1/workflows/w", body, headers...)
	}
	s.expectError(put(v1, "If-Match", `"1"`), 404, "not_found")
	s.expect(s.send("POST", "/v1/workflows", v1), 201, nil)
	if tag := s.send("GET", "/v1/workflows/w", "").header.Get("ETag"); tag != `"1"` {
		t.Fatalf("ETag = %q", tag)
	}

	s.expectError(put(v2), 428, "version_required")
	s.expectError(put(v2, "If-Match", "1"), 400, "invalid_request")
	r := put(v2, "If-Match", `"1"`)
	s.expect(r, 200, nil)
	if r.header.Get("ETag") != `"2"` {
		t.Fatalf("%+v", r)
	}
	// A second editor, still holding version 1, must not overwrite version 2.
	s.expectError(put(v1, "If-Match", `"1"`), 412, "version_mismatch")
	s.expectError(s.send("PUT", "/v1/workflows/other", v2, "If-Match", `"2"`), 400, "invalid_request")
}

func TestPagination(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	var want []string
	for i := range 7 {
		name := fmt.Sprintf("wf-%d", i)
		want = append(want, name)
		sp := newSpec(newTask("a"))
		sp.Name = name
		s.createWorkflow(sp)
	}
	var got []string
	for path := "/v1/workflows?limit=3"; path != ""; {
		var raw struct {
			Items []struct {
				ID string `json:"id"`
			} `json:"items"`
			NextCursor string `json:"next_cursor"`
		}
		s.expect(s.send("GET", path, ""), 200, &raw)
		for _, item := range raw.Items {
			got = append(got, item.ID)
		}
		path = ""
		if raw.NextCursor != "" {
			path = "/v1/workflows?limit=3&cursor=" + raw.NextCursor
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}

	e := s.startExecution("wf-0")
	s.startExecution("wf-1")
	s.awaitStatus(e.ID, "succeeded")
	r := s.send("GET", "/v1/executions?workflow=wf-0&status=succeeded", "")
	if !strings.Contains(r.body, e.ID) || strings.Contains(r.body, "wf-1") {
		t.Fatalf("%s", r.body)
	}
	s.expectError(s.send("GET", "/v1/executions?status=bogus", ""), 400, "invalid_request", "bogus")
	s.expectError(s.send("GET", "/v1/executions?limit=1000", ""), 400, "invalid_request")
}

func TestCLIUpdate(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	one, two := newSpec(newTask("a")).file(t), newSpec(newTask("a"), newTask("b")).file(t)
	runAPI(t, s.url, "workflow", "create", one)
	assertFails(t, runAPI(t, s.url, "workflow", "create", one), "already exists")
	if r := runAPI(t, s.url, "workflow", "update", two, "--version", "1"); r.stdout != "updated w version 2 (2 tasks)\n" {
		t.Fatalf("%+v", r)
	}
	assertFails(t, runAPI(t, s.url, "workflow", "update", one, "--version", "1"), "version")
	assertFails(t, runAPI(t, s.url, "workflow", "update", one), "usage")
}
