package logger

import "context"

type traceIDContextKey struct{}

// WithTraceID stores trace_id in context for downstream logging.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDContextKey{}, traceID)
}

// TraceIDFromContext gets trace_id from context if present.
func TraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(traceIDContextKey{}); v != nil {
		if traceID, ok := v.(string); ok {
			return traceID
		}
	}
	return ""
}
