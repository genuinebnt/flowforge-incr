package e2e

import (
	"bufio"
	"os/exec"
	"strings"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

// startGateway runs the gateway over the servers and returns a client for it.
func startGateway(t *testing.T, env []string, backends ...*server) *server {
	t.Helper()
	var urls []string
	for _, b := range backends {
		urls = append(urls, b.url)
	}
	cmd := exec.Command(buildTool(t, "flowforge-gateway", "FLOWFORGE_GATEWAY_BIN"))
	cmd.Env = append(cmd.Environ(), "FLOWFORGE_LISTEN=127.0.0.1:0",
		"FLOWFORGE_BACKENDS="+strings.Join(urls, ","), "FLOWFORGE_HEALTH_INTERVAL=100ms")
	cmd.Env = append(cmd.Env, env...)
	logs := &lockedBuffer{}
	cmd.Stderr = logs
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	g := &server{t: t, cmd: cmd, logs: logs}
	t.Cleanup(g.kill)
	lines := bufio.NewScanner(stdout)
	if !lines.Scan() {
		t.Fatalf("gateway did not start: %s", logs)
	}
	g.url = "http://" + strings.TrimPrefix(lines.Text(), "listening on ")
	return g
}

// Two servers behind a gateway: one is stopped and another killed and clients
// carry on, including a live event stream.
func TestGatewayHidesAServerFailure(t *testing.T) {
	db := pgtest.Schema(t)
	a := startServer(t, db, "FLOWFORGE_DRAIN_TIMEOUT=100ms")
	b := startServer(t, db, "FLOWFORGE_DRAIN_TIMEOUT=100ms")
	g := startGateway(t, []string{"FLOWFORGE_BALANCE=round-robin"}, a, b)

	g.createWorkflow(newSpec(task{ID: "a", DurationMS: 1500}, newTask("b", "a")))
	e := g.startExecution("w")
	for range 10 {
		g.expect(g.send("GET", "/v1/executions", ""), 200, nil)
	}
	watched := make(chan result, 1)
	go func() { watched <- runAPI(t, g.url, "execution", "watch", e.ID) }()
	time.Sleep(300 * time.Millisecond)
	a.kill()
	for range 20 {
		g.expect(g.send("GET", "/v1/executions/"+e.ID, ""), 200, nil)
	}
	r := <-watched
	if r.code != 0 || !strings.HasSuffix(r.stdout, "execution "+e.ID+" succeeded\n") {
		t.Fatalf("%+v", r)
	}
	if got := strings.Count(r.stdout, "task b succeeded"); got != 1 {
		t.Fatalf("saw b succeed %d times:\n%s", got, r.stdout)
	}
	b.kill()
	time.Sleep(300 * time.Millisecond)
	g.expect(g.send("GET", "/v1/executions", ""), 503, nil)
}
