package e2e

import (
	"net/url"
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

func TestHealth(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.expect(s.send("GET", "/healthz", ""), 204, nil)
	s.expect(s.send("GET", "/readyz", ""), 204, nil)
	if code := s.stop(); code != 0 {
		t.Fatalf("clean shutdown exited %d", code)
	}
}

func TestWorkflowResource(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	var list struct{ Items []map[string]any }
	r := s.send("GET", "/v1/workflows", "")
	s.expect(r, 200, &list)
	if !strings.Contains(r.body, `"items":[]`) {
		t.Fatalf("an empty list must be [], got %s", r.body)
	}

	name := "video processing/v2" // needs escaping in a URL
	body := spec{Name: name, Tasks: []task{newTask("b", "a"), newTask("a")}}.json(t)
	var created map[string]any
	r = s.send("POST", "/v1/workflows", body)
	s.expect(r, 201, &created)
	if created["id"] != name || created["version"] != 1.0 || created["task_count"] != 2.0 {
		t.Fatalf("%s", r.body)
	}
	s.expectError(s.send("POST", "/v1/workflows", body), 409, "already_exists", name)

	// The Location header must lead back to the new workflow.
	got := s.send("GET", r.header.Get("Location"), "")
	s.expect(got, 200, nil)
	if !strings.Contains(got.body, `"definition":{"name":"video processing/v2"`) {
		t.Fatalf("%s", got.body)
	}
	if direct := s.send("GET", "/v1/workflows/"+url.PathEscape(name), ""); direct.body != got.body {
		t.Fatalf("%s", direct.body)
	}
}

func TestErrorFormat(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	post := func(body string) response { return s.send("POST", "/v1/workflows", body) }

	s.expectError(post(`{ nope`), 400, "invalid_workflow", "invalid")
	s.expectError(post(newSpec(newTask("a", "ghost")).json(t)), 422, "unknown_dependency", "ghost")
	s.expectError(post(newSpec(newTask("a"), newTask("a")).json(t)), 422, "duplicate_task", "a")
	s.expectError(post(newSpec(newTask("a", "a")).json(t)), 422, "cycle", "a -> a")
	s.expectError(s.send("POST", "/v1/workflows", "{}", "Content-Type", "text/plain"), 415, "unsupported_media_type")
	s.expectError(post(strings.Repeat(" ", 5<<20)), 413, "payload_too_large")
	s.expectError(s.send("GET", "/v1/workflows/nope", ""), 404, "not_found", "nope")
	s.expectError(s.send("GET", "/v1/nothing", ""), 404, "not_found")

	r := s.send("DELETE", "/v1/workflows", "")
	s.expectError(r, 405, "method_not_allowed")
	if !strings.Contains(r.header.Get("Allow"), "POST") {
		t.Fatalf("Allow = %q", r.header.Get("Allow"))
	}
}
