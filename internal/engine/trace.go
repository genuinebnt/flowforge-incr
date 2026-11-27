package engine

import "context"

type traceKey struct{}

// WithTraceParent records, for work about to be created, which trace caused it.
// The value is a W3C traceparent header. The engine only carries it: it knows
// nothing about any tracing library.
func WithTraceParent(ctx context.Context, traceParent string) context.Context {
	return context.WithValue(ctx, traceKey{}, traceParent)
}

// TraceParent returns the value set by WithTraceParent, or "".
func TraceParent(ctx context.Context) string {
	s, _ := ctx.Value(traceKey{}).(string)
	return s
}
