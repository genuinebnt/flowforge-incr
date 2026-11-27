package e2e

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

const (
	operatorToken = "operator-token-0123456789"
	viewerToken   = "viewer-token-0123456789"
)

func TestAuthentication(t *testing.T) {
	s := startServer(t, pgtest.Schema(t), "FLOWFORGE_AUTH=",
		"FLOWFORGE_API_TOKENS=ci:operator:"+operatorToken+",dash:viewer:"+viewerToken)
	body := newSpec(newTask("a")).json(t)
	as := func(token, method, path, body string) response {
		return s.send(method, path, body, "Authorization", "Bearer "+token)
	}

	s.expectError(s.send("GET", "/v1/workflows", ""), 401, "unauthenticated")
	s.expectError(as("wrong-token-000000000000", "GET", "/v1/workflows", ""), 401, "unauthenticated")
	// An unknown route must not be probeable without credentials.
	s.expectError(s.send("GET", "/v1/nothing", ""), 401, "unauthenticated")
	s.expect(s.send("GET", "/healthz", ""), 204, nil)

	s.expectError(as(viewerToken, "POST", "/v1/workflows", body), 403, "forbidden")
	s.expect(as(operatorToken, "POST", "/v1/workflows", body), 201, nil)
	s.expect(as(viewerToken, "GET", "/v1/workflows/w", ""), 200, nil)
	s.expectError(as(viewerToken, "POST", "/v1/workflows/w/executions", ""), 403, "forbidden")

	if strings.Contains(s.logs.String(), operatorToken) {
		t.Fatal("a token was logged")
	}

	t.Setenv("FLOWFORGE_TOKEN", viewerToken)
	if r := runAPI(t, s.url, "workflow", "list"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	t.Setenv("FLOWFORGE_TOKEN", "")
	assertFails(t, runAPI(t, s.url, "workflow", "list"), "bearer token")
}

func TestServerRefusesToStartOpenByAccident(t *testing.T) {
	cmd := exec.Command(buildServer(t))
	cmd.Env = append(os.Environ(), "FLOWFORGE_DATABASE_URL="+pgtest.Schema(t),
		"FLOWFORGE_LISTEN=127.0.0.1:0", "FLOWFORGE_AUTH=", "FLOWFORGE_API_TOKENS=")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "FLOWFORGE_API_TOKENS") {
		t.Fatalf("err %v: %s", err, out)
	}
}
