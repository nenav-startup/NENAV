package middleware

import (
	"fmt"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// MetricsCollector tracks HTTP request counts and latencies for Prometheus scraping.
type MetricsCollector struct {
	startTime   time.Time
	mu          sync.RWMutex
	counts      map[string]*atomic.Int64
	durationSum atomic.Int64 // microseconds
	totalReqs   atomic.Int64
	errorReqs   atomic.Int64
}

func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		startTime: time.Now(),
		counts:    make(map[string]*atomic.Int64),
	}
}

func (m *MetricsCollector) counter(key string) *atomic.Int64 {
	m.mu.RLock()
	c, ok := m.counts[key]
	m.mu.RUnlock()
	if ok {
		return c
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok = m.counts[key]; ok {
		return c
	}
	c = &atomic.Int64{}
	m.counts[key] = c
	return c
}

// Middleware records request counts and durations without blocking responses.
func (m *MetricsCollector) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := &statusWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(ww, r)

		elapsedUs := time.Since(start).Microseconds()
		m.totalReqs.Add(1)
		m.durationSum.Add(elapsedUs)
		if ww.statusCode >= 500 {
			m.errorReqs.Add(1)
		}

		statusBucket := fmt.Sprintf("%dxx", ww.statusCode/100)
		key := fmt.Sprintf(`method="%s",status="%s"`, r.Method, statusBucket)
		m.counter(key).Add(1)
	})
}

// HandleMetrics exposes Prometheus text exposition format at GET /metrics.
func (m *MetricsCollector) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	uptime := time.Since(m.startTime).Seconds()
	total := m.totalReqs.Load()
	errors := m.errorReqs.Load()
	durationSec := float64(m.durationSum.Load()) / 1e6

	_, _ = fmt.Fprintf(w, "# HELP nenav_process_uptime_seconds Process uptime in seconds.\n")
	_, _ = fmt.Fprintf(w, "# TYPE nenav_process_uptime_seconds gauge\n")
	_, _ = fmt.Fprintf(w, "nenav_process_uptime_seconds %.3f\n", uptime)
	_, _ = fmt.Fprintf(w, "# HELP nenav_http_requests_total Total HTTP requests handled.\n")
	_, _ = fmt.Fprintf(w, "# TYPE nenav_http_requests_total counter\n")
	_, _ = fmt.Fprintf(w, "nenav_http_requests_total %d\n", total)
	_, _ = fmt.Fprintf(w, "# HELP nenav_http_5xx_errors_total Total HTTP 5xx responses.\n")
	_, _ = fmt.Fprintf(w, "# TYPE nenav_http_5xx_errors_total counter\n")
	_, _ = fmt.Fprintf(w, "nenav_http_5xx_errors_total %d\n", errors)
	_, _ = fmt.Fprintf(w, "# HELP nenav_http_request_duration_seconds_sum Cumulative HTTP request duration in seconds.\n")
	_, _ = fmt.Fprintf(w, "# TYPE nenav_http_request_duration_seconds_sum counter\n")
	_, _ = fmt.Fprintf(w, "nenav_http_request_duration_seconds_sum %.6f\n", durationSec)

	m.mu.RLock()
	keys := make([]string, 0, len(m.counts))
	for k := range m.counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		_, _ = fmt.Fprintf(w, "nenav_http_requests_by_status_total{%s} %d\n", k, m.counts[k].Load())
	}
	m.mu.RUnlock()
}
