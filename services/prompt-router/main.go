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
	logger := observability.NewLogger("prompt-router", os.Stdout)
	client := &http.Client{Timeout: 2 * time.Second}

	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	mux.HandleFunc("/route", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		_, span := observability.StartTraceFromRequest(r)
		status := http.StatusOK
		errMsg := ""

		req, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, "http://localhost:8085/ingest", nil)
		observability.InjectTrace(req, span)
		if _, err := client.Do(req); err != nil {
			status = http.StatusBadGateway
			errMsg = err.Error()
		}

		_ = json.NewEncoder(w).Encode(map[string]string{"route": "primary"})
		latency := time.Since(start)
		metrics.Record("prompt-router", "/route", r.Method, strconv.Itoa(status), latency.Seconds())
		logger.Emit(observability.LogEvent{TraceID: span.TraceID, SpanID: span.SpanID, RequestID: r.Header.Get("X-Request-ID"), LatencyMS: latency.Milliseconds(), StatusCode: status, Error: errMsg, Message: "prompt routing complete"})
	})

	_ = http.ListenAndServe(":8083", mux)
}
