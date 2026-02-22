package observability

import (
	"encoding/json"
	"io"
	"log"
	"time"
)

type LogEvent struct {
	Timestamp  time.Time `json:"timestamp"`
	Service    string    `json:"service"`
	TraceID    string    `json:"trace_id"`
	SpanID     string    `json:"span_id"`
	RequestID  string    `json:"request_id"`
	LatencyMS  int64     `json:"latency_ms"`
	StatusCode int       `json:"status_code"`
	Error      string    `json:"error"`
	Message    string    `json:"message"`
}

type Logger struct {
	service string
	logger  *log.Logger
}

func NewLogger(service string, out io.Writer) *Logger {
	return &Logger{service: service, logger: log.New(out, "", 0)}
}

func (l *Logger) Emit(evt LogEvent) {
	evt.Timestamp = time.Now().UTC()
	evt.Service = l.service
	payload, _ := json.Marshal(evt)
	l.logger.Println(string(payload))
}
