package observability

import (
	"fmt"
	"net/http"
	"runtime"
	"sort"
	"strings"
	"sync"
)

type metricKey struct {
	Service string
	Route   string
	Method  string
	Status  string
}

type Metrics struct {
	mu                      sync.Mutex
	httpRequestsTotal       map[metricKey]uint64
	http5xxErrorsTotal      map[metricKey]uint64
	httpRequestDurationSecs map[metricKey]float64
	cpuThrottledSeconds     float64
}

func NewMetrics() *Metrics {
	return &Metrics{
		httpRequestsTotal:       map[metricKey]uint64{},
		http5xxErrorsTotal:      map[metricKey]uint64{},
		httpRequestDurationSecs: map[metricKey]float64{},
	}
}

func (m *Metrics) Record(service, route, method, status string, durationSeconds float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := metricKey{Service: service, Route: route, Method: method, Status: status}
	m.httpRequestsTotal[k]++
	m.httpRequestDurationSecs[k] += durationSeconds
	if strings.HasPrefix(status, "5") {
		m.http5xxErrorsTotal[k]++
	}
}

func (m *Metrics) AddCPUThrottled(seconds float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cpuThrottledSeconds += seconds
}

func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()

		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintln(w, "# TYPE http_requests_total counter")
		keys := make([]metricKey, 0, len(m.httpRequestsTotal))
		for k := range m.httpRequestsTotal {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			return fmt.Sprintf("%v", keys[i]) < fmt.Sprintf("%v", keys[j])
		})
		for _, k := range keys {
			fmt.Fprintf(w, "http_requests_total{service=\"%s\",route=\"%s\",method=\"%s\",status=\"%s\"} %d\n", k.Service, k.Route, k.Method, k.Status, m.httpRequestsTotal[k])
		}

		fmt.Fprintln(w, "# TYPE http_request_duration_seconds counter")
		for _, k := range keys {
			fmt.Fprintf(w, "http_request_duration_seconds{service=\"%s\",route=\"%s\",method=\"%s\",status=\"%s\"} %.6f\n", k.Service, k.Route, k.Method, k.Status, m.httpRequestDurationSecs[k])
		}

		fmt.Fprintln(w, "# TYPE http_5xx_errors_total counter")
		for k, v := range m.http5xxErrorsTotal {
			fmt.Fprintf(w, "http_5xx_errors_total{service=\"%s\",route=\"%s\",method=\"%s\",status=\"%s\"} %d\n", k.Service, k.Route, k.Method, k.Status, v)
		}

		fmt.Fprintln(w, "# TYPE cpu_throttled_seconds_total counter")
		fmt.Fprintf(w, "cpu_throttled_seconds_total %.3f\n", m.cpuThrottledSeconds)
		fmt.Fprintln(w, "# TYPE goroutines_active gauge")
		fmt.Fprintf(w, "goroutines_active %d\n", runtime.NumGoroutine())
	})
}
