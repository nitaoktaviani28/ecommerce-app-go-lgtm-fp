package observability

// TraceHeaders adalah header W3C trace context yang dipakai OpenTelemetry.
// Gateway perlu mengizinkan header ini di CORS supaya browser (Faro) bisa
// meneruskan trace ke backend.
const TraceHeaders = "traceparent, tracestate"
