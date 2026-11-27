package e2e

import (
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"syscall"
	"testing"
	"time"

	collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"

	"flowforge/internal/pgtest"
)

type span struct{ service, name, trace, id, parent string }

// fakeCollector receives spans the way a real OpenTelemetry collector would.
type fakeCollector struct {
	mu    sync.Mutex
	spans []span
}

func (c *fakeCollector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var request collector.ExportTraceServiceRequest
	if err := proto.Unmarshal(body, &request); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, rs := range request.ResourceSpans {
		service := ""
		for _, a := range rs.Resource.Attributes {
			if a.Key == "service.name" {
				service = a.Value.GetStringValue()
			}
		}
		for _, ss := range rs.ScopeSpans {
			for _, s := range ss.Spans {
				c.spans = append(c.spans, span{service, s.Name, hex.EncodeToString(s.TraceId),
					hex.EncodeToString(s.SpanId), hex.EncodeToString(s.ParentSpanId)})
			}
		}
	}
}

// One trace follows a request into the server's scheduler and then into a
// separate worker process.
func TestOneTraceAcrossProcesses(t *testing.T) {
	sink := &fakeCollector{}
	otlp := httptest.NewServer(sink)
	defer otlp.Close()
	export := "OTEL_EXPORTER_OTLP_ENDPOINT=" + otlp.URL
	s := queueServer(t, pgtest.Schema(t), export)
	worker, _ := start(t, buildTool(t, "flowforge-worker", "FLOWFORGE_WORKER_BIN"),
		export, "FLOWFORGE_SCHEDULER_URL="+s.internalURL)
	s.createWorkflow(newSpec(newTask("a")))

	const traceID, caller = "4bf92f3577b34da6a3ce929d0e0e4736", "00f067aa0ba902b7"
	var e execution
	s.expect(s.send("POST", "/v1/workflows/w/executions", "", "traceparent", "00-"+traceID+"-"+caller+"-01"), 202, &e)
	s.awaitStatus(e.ID, "succeeded")
	// Stopping makes both processes send what they still hold.
	_ = worker.Process.Signal(syscall.SIGTERM)
	_ = worker.Wait()
	s.stop()
	time.Sleep(200 * time.Millisecond)

	sink.mu.Lock()
	defer sink.mu.Unlock()
	byName := map[string]span{}
	for _, sp := range sink.spans {
		if sp.trace == traceID {
			byName[sp.name] = sp
		}
	}
	request, run, work := byName["POST /v1/workflows/{id}/executions"], byName["task.run"], byName["task.execute"]
	if request.parent != caller || run.parent != request.id || work.parent != run.id {
		t.Fatalf("broken chain: %+v", byName)
	}
	if run.service != "flowforge-server" || work.service != "flowforge-worker" {
		t.Fatalf("%s %s", run.service, work.service)
	}
}
