package observability

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
)

type traceContextKey struct{}

type TraceContext struct {
	TraceID string
	SpanID  string
}

func SetupTracing() (func(context.Context) error, error) {
	return func(context.Context) error { return nil }, nil
}

func StartTraceFromRequest(r *http.Request) (context.Context, TraceContext) {
	traceID := randomHex(16)
	parentSpan := randomHex(8)
	if tp := r.Header.Get("traceparent"); tp != "" {
		parts := strings.Split(tp, "-")
		if len(parts) >= 4 {
			traceID = parts[1]
			parentSpan = parts[2]
		}
	}
	ctx := context.WithValue(r.Context(), traceContextKey{}, TraceContext{TraceID: traceID, SpanID: parentSpan})
	return ctx, TraceContext{TraceID: traceID, SpanID: randomHex(8)}
}

func InjectTrace(req *http.Request, tc TraceContext) {
	req.Header.Set("traceparent", "00-"+tc.TraceID+"-"+tc.SpanID+"-01")
}

func randomHex(sizeBytes int) string {
	b := make([]byte, sizeBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
