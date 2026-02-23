package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/example/gofaultline/observability"
)

func main() {
	metrics := observability.NewMetrics()
	logger := observability.NewLogger("telemetry-sink", os.Stdout)
	client := &http.Client{Timeout: 500 * time.Millisecond}

	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	mux.HandleFunc("/ingest", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		_, span := observability.StartTraceFromRequest(r)
		status := http.StatusAccepted
		errMsg := ""

		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://localhost:8099/sink", nil)
		observability.InjectTrace(req, span)
		if _, err := client.Do(req); err != nil {
			errMsg = err.Error()
		}

		_ = json.NewEncoder(w).Encode(map[string]string{"ingest": "ok"})
		latency := time.Since(start)
		metrics.Record("telemetry-sink", "/ingest", r.Method, strconv.Itoa(status), latency.Seconds())
		logger.Emit(observability.LogEvent{TraceID: span.TraceID, SpanID: span.SpanID, RequestID: r.Header.Get("X-Request-ID"), LatencyMS: latency.Milliseconds(), StatusCode: status, Error: errMsg, Message: "telemetry ingest complete"})
	})

	_ = http.ListenAndServe(":8085", mux)
}
