package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/example/gofaultline/chaos"
	"github.com/example/gofaultline/observability"
)

func main() {
	shutdown, _ := observability.SetupTracing()
	defer shutdown(context.Background())

	metrics := observability.NewMetrics()
	logger := observability.NewLogger("portkey-gateway", os.Stdout)
	chaosRuntime := chaos.NewRuntime()
	_ = chaosRuntime.Load("scenarios/scenario-latency.yaml")

	client := &http.Client{Timeout: 2 * time.Second}
	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	mux.HandleFunc("/chat", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		_, span := observability.StartTraceFromRequest(r)

		if d := chaosRuntime.InjectLatency(); d > 0 {
			time.Sleep(d)
		}

		status := http.StatusOK
		errMsg := ""
		provider := "llm1"

		primaryReq, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, "http://localhost:8081/generate", r.Body)
		primaryReq.Header.Set("Content-Type", "application/json")
		observability.InjectTrace(primaryReq, span)
		primaryResp, primaryErr := client.Do(primaryReq)

		if primaryErr != nil || chaosRuntime.ShouldError() {
			provider = "llm2"
			fallbackReq, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, "http://localhost:8082/generate", nil)
			fallbackReq.Header.Set("Content-Type", "application/json")
			observability.InjectTrace(fallbackReq, span)
			fallbackResp, fallbackErr := client.Do(fallbackReq)
			if fallbackErr != nil {
				status = http.StatusBadGateway
				errMsg = "both llm1 and llm2 unavailable"
				http.Error(w, errMsg, status)
			} else {
				defer fallbackResp.Body.Close()
				_ = json.NewEncoder(w).Encode(map[string]string{"provider": provider, "result": "fallback completion"})
			}
		} else {
			defer primaryResp.Body.Close()
			_ = json.NewEncoder(w).Encode(map[string]string{"provider": provider, "result": "primary completion"})
		}

		latency := time.Since(start)
		metrics.Record("portkey-gateway", "/chat", r.Method, strconv.Itoa(status), latency.Seconds())
		logger.Emit(observability.LogEvent{TraceID: span.TraceID, SpanID: span.SpanID, RequestID: r.Header.Get("X-Request-ID"), LatencyMS: latency.Milliseconds(), StatusCode: status, Error: errMsg, Message: "portkey chat request complete"})
	})

	_ = http.ListenAndServe(":8080", mux)
}
