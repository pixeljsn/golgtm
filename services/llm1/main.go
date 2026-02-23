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
	logger := observability.NewLogger("llm1", os.Stdout)
	client := &http.Client{Timeout: 2 * time.Second}

	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	mux.HandleFunc("/generate", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		_, span := observability.StartTraceFromRequest(r)

		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://localhost:8083/route", nil)
		observability.InjectTrace(req, span)
		_, err := client.Do(req)
		status := http.StatusOK
		errMsg := ""
		if err != nil {
			status = http.StatusBadGateway
			errMsg = err.Error()
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"provider": "llm1", "output": "primary model output"})

		latency := time.Since(start)
		metrics.Record("llm1", "/generate", r.Method, strconv.Itoa(status), latency.Seconds())
		logger.Emit(observability.LogEvent{TraceID: span.TraceID, SpanID: span.SpanID, RequestID: r.Header.Get("X-Request-ID"), LatencyMS: latency.Milliseconds(), StatusCode: status, Error: errMsg, Message: "llm1 completion complete"})
	})

	_ = http.ListenAndServe(":8081", mux)
}
