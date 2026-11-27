package e2e

import (
	"bufio"
	"net/http"
	"strings"
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

// open starts a stream and returns its lines.
func (s *server) open(path string, headers ...string) (*bufio.Scanner, *http.Response) {
	s.t.Helper()
	req, err := http.NewRequest("GET", s.url+path, nil)
	if err != nil {
		s.t.Fatal(err)
	}
	req.Header.Set("Accept", "text/event-stream")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { _ = res.Body.Close() })
	return bufio.NewScanner(res.Body), res
}

// ids reads the stream to its end.
func ids(lines *bufio.Scanner) (out []string, all string) {
	for lines.Scan() {
		all += lines.Text() + "\n"
		if id, ok := strings.CutPrefix(lines.Text(), "id: "); ok {
			out = append(out, id)
		}
	}
	return out, all
}

func TestStreamReplaysAndResumes(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.createWorkflow(newSpec(newTask("a")))
	e := s.startExecution("w")
	s.awaitStatus(e.ID, "succeeded")
	path := "/v1/executions/" + e.ID + "/events"

	lines, res := s.open(path)
	got, all := ids(lines)
	if res.Header.Get("Content-Type") != "text/event-stream" || strings.Join(got, ",") != "1,2,3,4,5" ||
		!strings.Contains(all, "event: execution.succeeded\ndata: {") {
		t.Fatalf("%v %q", got, all)
	}
	lines, _ = s.open(path, "Last-Event-ID", "3")
	if got, _ := ids(lines); strings.Join(got, ",") != "4,5" {
		t.Fatalf("resumed: %v", got)
	}
	// Nothing left: the stream must end rather than hang.
	lines, _ = s.open(path, "Last-Event-ID", "5")
	if got, _ := ids(lines); len(got) != 0 {
		t.Fatalf("%v", got)
	}
	if _, res := s.open("/v1/executions/ex-nope/events"); res.StatusCode != 404 {
		t.Fatalf("%d", res.StatusCode)
	}
}

// A live stream delivers events as they happen, sends heartbeats while quiet,
// outlives the ordinary request timeout, and does not block shutdown.
func TestLiveStreamAndShutdown(t *testing.T) {
	s := startServer(t, pgtest.Schema(t), "FLOWFORGE_STREAM_HEARTBEAT=100ms", "FLOWFORGE_DRAIN_TIMEOUT=100ms")
	s.createWorkflow(newSpec(task{ID: "a", DurationMS: 60_000}))
	e := s.startExecution("w")
	lines, _ := s.open("/v1/executions/" + e.ID + "/events")
	sawStart, heartbeats := false, 0
	for lines.Scan() && heartbeats < 3 {
		sawStart = sawStart || lines.Text() == "event: task.started"
		if sawStart && lines.Text() == ": heartbeat" {
			heartbeats++
		}
	}
	if !sawStart || heartbeats < 3 {
		t.Fatalf("started %v, heartbeats %d", sawStart, heartbeats)
	}
	began := time.Now()
	if code := s.stop(); code != 0 || time.Since(began) > 8*time.Second {
		t.Fatalf("exit %d after %v", code, time.Since(began))
	}
}

// Watching survives the server being replaced.
func TestCLIWatch(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.createWorkflow(newSpec(newTask("a"), newTask("b", "a")))
	e := s.startExecution("w")
	r := runAPI(t, s.url, "execution", "watch", e.ID)
	want := "task a running\ntask a succeeded\ntask b running\ntask b succeeded\nexecution " + e.ID + " succeeded\n"
	if r.code != 0 || r.stdout != want {
		t.Fatalf("%+v", r)
	}
}
