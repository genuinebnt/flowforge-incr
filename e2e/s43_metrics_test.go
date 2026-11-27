package e2e

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

func (s *server) metrics() string {
	s.t.Helper()
	m := regexp.MustCompile(`"metrics listening","address":"([^"]+)"`)
	var address []string
	for deadline := time.Now().Add(5 * time.Second); address == nil; time.Sleep(10 * time.Millisecond) {
		if address = m.FindStringSubmatch(s.logs.String()); time.Now().After(deadline) {
			s.t.Fatal("no metrics address")
		}
	}
	res, err := http.Get("http://" + address[1] + "/metrics")
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return string(body)
}

func TestMetrics(t *testing.T) {
	s := startServer(t, pgtest.Schema(t), "FLOWFORGE_ADMIN_LISTEN=127.0.0.1:0")
	s.createWorkflow(newSpec(newTask("a"), newTask("b", "a")))
	s.awaitStatus(s.startExecution("w").ID, "succeeded")
	for i := range 20 {
		s.send("GET", "/v1/executions/ex-unknown-"+strings.Repeat("x", i), "")
		s.send("GET", "/v1/nonsense-"+strings.Repeat("y", i), "")
	}
	got := s.metrics()
	for _, want := range []string{
		`flowforge_task_attempts_total{outcome="succeeded"} 2`,
		`flowforge_executions_finished_total{status="succeeded"} 1`,
		`flowforge_http_requests_total{route="GET /v1/executions/{id}",status="404"} 20`,
		`flowforge_http_requests_total{route="unmatched",status="404"} 20`,
		`flowforge_backlog_items{queue="outbox"}`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("lacks %s:\n%s", want, got)
		}
	}
	// Callers must not be able to create label values.
	if strings.Contains(got, "nonsense") || strings.Contains(got, "ex-unknown") {
		t.Fatal("a raw path became a label")
	}
	if r := s.send("GET", "/metrics", ""); r.status == 200 {
		t.Fatal("metrics are exposed on the public port")
	}
}
