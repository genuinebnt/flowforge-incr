package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"flowforge/internal/engine"
)

// request -> scheduler span -> worker span must form one chain, joined to the
// caller's own trace, with only the traceparent string carried between them.
func TestContextCrossesTheBoundaries(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	tracing := NewTracingWith(provider.Tracer("test"), provider.Shutdown)

	var stored string
	handler := tracing.HTTP(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		stored = engine.TraceParent(r.Context()) // what would go in the database
		tracing.Route(r.Context(), "POST /x", 202)
	}))
	req := httptest.NewRequest("POST", "/x", nil)
	req.Header.Set("traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	handler.ServeHTTP(httptest.NewRecorder(), req)

	var queued string
	scheduler := tracing.Runner("schedule", engine.RunnerFunc(func(_ context.Context, job engine.Job) error {
		queued = job.TraceParent // what would go in the job
		return nil
	}))
	_ = scheduler.Run(t.Context(), engine.Job{TraceParent: stored})
	worker := tracing.Runner("work", engine.RunnerFunc(func(context.Context, engine.Job) error { return nil }))
	_ = worker.Run(t.Context(), engine.Job{TraceParent: queued})

	spans := recorder.Ended()
	if len(spans) != 3 {
		t.Fatalf("%d spans", len(spans))
	}
	for i, name := range []string{"POST /x", "schedule", "work"} {
		if spans[i].Name() != name || spans[i].SpanContext().TraceID().String() != "0af7651916cd43dd8448eb211c80319c" {
			t.Fatalf("span %d: %s %s", i, spans[i].Name(), spans[i].SpanContext().TraceID())
		}
	}
	if spans[0].Parent().SpanID().String() != "b7ad6b7169203331" ||
		spans[1].Parent().SpanID() != spans[0].SpanContext().SpanID() ||
		spans[2].Parent().SpanID() != spans[1].SpanContext().SpanID() {
		t.Fatal("the parents do not form a chain")
	}
}
