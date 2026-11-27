package telemetry

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	"flowforge/internal/engine"
)

// A trace is the story of one piece of work across processes. It is made of
// spans, each with a parent. Between processes, the parent travels as a W3C
// "traceparent" value: version-traceid-spanid-flags.

var propagator = propagation.TraceContext{}

// Tracing creates spans for this process.
type Tracing struct {
	tracer trace.Tracer
	// Shutdown sends any spans still waiting.
	Shutdown func(context.Context) error
}

// NewTracing builds tracing for a service. Spans are exported if the standard
// OTEL_EXPORTER_OTLP_ENDPOINT is set. Otherwise none are recorded, though an
// incoming trace context is still passed on.
func NewTracing(ctx context.Context, service string) (*Tracing, error) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return &Tracing{noop.NewTracerProvider().Tracer(service), func(context.Context) error { return nil }}, nil
	}
	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("set up trace export: %w", err)
	}
	// Spans are sent in batches from a background goroutine, so a slow
	// collector does not slow the work. If it falls behind, spans are dropped.
	provider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewSchemaless(attribute.String("service.name", service))))
	return NewTracingWith(provider.Tracer(service), provider.Shutdown), nil
}

// NewTracingWith builds tracing on an existing tracer, which tests use.
func NewTracingWith(tracer trace.Tracer, shutdown func(context.Context) error) *Tracing {
	return &Tracing{tracer, shutdown}
}

func inject(ctx context.Context) string {
	carrier := propagation.MapCarrier{}
	propagator.Inject(ctx, carrier)
	return carrier["traceparent"]
}

func extract(ctx context.Context, traceParent string) context.Context {
	return propagator.Extract(ctx, propagation.MapCarrier{"traceparent": traceParent})
}

// HTTP starts a span for each request, continuing the caller's trace if it sent
// one, and records it as the cause of any work the request creates.
//
// Health checks are skipped: they would bury everything else.
func (t *Tracing) HTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r)
			return
		}
		ctx := propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		ctx, span := t.tracer.Start(ctx, "HTTP "+r.Method, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		next.ServeHTTP(w, r.WithContext(engine.WithTraceParent(ctx, inject(ctx))))
	})
}

// Route names the request's span after its route, once that is known.
func (t *Tracing) Route(ctx context.Context, route string, status int) {
	span := trace.SpanFromContext(ctx)
	span.SetName(route)
	span.SetAttributes(attribute.String("http.route", route), attribute.Int("http.response.status_code", status))
	if status >= 500 {
		span.SetStatus(codes.Error, "server error")
	}
}

// Runner traces each attempt as a child of whatever caused the job, and passes
// itself on as the parent of what next does. Wrapping both the scheduler's
// runner and the worker's gives a chain across the two processes.
//
// Unlike metric labels, span attributes may hold ids: spans are individual
// records, not time series.
func (t *Tracing) Runner(name string, next engine.Runner) engine.Runner {
	return engine.RunnerFunc(func(ctx context.Context, job engine.Job) error {
		ctx, span := t.tracer.Start(extract(ctx, job.TraceParent), name, trace.WithAttributes(
			attribute.String("flowforge.execution_id", job.ExecutionID),
			attribute.String("flowforge.task_id", job.Task.ID),
			attribute.Int("flowforge.attempt", job.Attempt)))
		defer span.End()
		job.TraceParent = inject(ctx)
		err := next.Run(ctx, job)
		if err != nil {
			span.SetStatus(codes.Error, err.Error())
		}
		return err
	})
}
