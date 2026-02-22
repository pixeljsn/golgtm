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
	logger := observability.NewLogger("llm2", os.Stdout)
	client := &http.Client{Timeout: 2 * time.Second}

	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	mux.HandleFunc("/generate", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		_, span := observability.StartTraceFromRequest(r)

		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://localhost:8084/check", nil)
		observability.InjectTrace(req, span)
		_, err := client.Do(req)
		status := http.StatusOK
		errMsg := ""
		if err != nil {
			status = http.StatusBadGateway
			errMsg = err.Error()
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"provider": "llm2", "output": "fallback model output"})

		latency := time.Since(start)
		metrics.Record("llm2", "/generate", r.Method, strconv.Itoa(status), latency.Seconds())
		logger.Emit(observability.LogEvent{TraceID: span.TraceID, SpanID: span.SpanID, RequestID: r.Header.Get("X-Request-ID"), LatencyMS: latency.Milliseconds(), StatusCode: status, Error: errMsg, Message: "llm2 completion complete"})
	})

	_ = http.ListenAndServe(":8082", mux)
}
