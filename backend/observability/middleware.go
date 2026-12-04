package observability

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"go.opentelemetry.io/otel/trace"
)

// accessLog menulis satu baris JSON per request ke stdout.
// Field-nya dibaca Alloy (stage.json) lalu dipakai di Loki sebagai field terstruktur,
// sehingga bisa difilter tanpa regex, misalnya: {namespace="ecommerce"} | json | status >= 500
var accessLog = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// statusRecorder captures the response status code so it can be logged (default 200 if WriteHeader is never called).
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func loggingMiddleware(serviceName string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		// trace_id cocok dengan derivedFields Loki di grafana-values.yaml agar log bisa lompat ke Tempo.
		traceID := trace.SpanContextFromContext(r.Context()).TraceID().String()

		next.ServeHTTP(rec, r)

		// Level mengikuti status HTTP supaya error mudah difilter: level="error" = 5xx.
		level := slog.LevelInfo
		switch {
		case rec.status >= 500:
			level = slog.LevelError
		case rec.status >= 400:
			level = slog.LevelWarn
		}

		accessLog.Log(r.Context(), level, "request",
			"service", serviceName,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", float64(time.Since(start).Microseconds())/1000,
			"remote", r.RemoteAddr,
			"trace_id", traceID,
		)
	})
}

func WrapHandler(serviceName string, handler http.Handler) http.Handler {
	h := loggingMiddleware(serviceName, handler)
	h = TracingMiddleware(serviceName, h)
	return h
}
