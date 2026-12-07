package observability

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/trace"
)

// LogError mencatat kejadian error sebagai JSON dengan level "error" dan trace_id.
// Di Loki bisa difilter dengan: {namespace="ecommerce"} | json | level="error"
// dan trace_id-nya bisa diklik untuk lompat ke Tempo.
//
// Pemakaian di handler:
//
//	observability.LogError(r.Context(), "payment failed", "order", order.ID, "reason", reason)
func LogError(ctx context.Context, msg string, args ...any) {
	traceID := trace.SpanContextFromContext(ctx).TraceID().String()
	args = append(args, "trace_id", traceID)
	accessLog.Log(ctx, slog.LevelError, msg, args...)
}
