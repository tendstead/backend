// Package metrics instruments Go HTTP services without opening a listener.
package metrics

import (
	"github.com/felixge/httpsnoop"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
	"strconv"
	"strings"
)

// Registry owns one service's metrics and accepts application collectors.
type Registry struct {
	*prometheus.Registry
	requests *prometheus.CounterVec
	latency  *prometheus.HistogramVec
	active   prometheus.Gauge
}

func New() *Registry {
	r := &Registry{
		Registry: prometheus.NewRegistry(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "tendstead_http_requests_total", Help: "Completed HTTP requests."}, []string{"method", "route", "status_class"}),
		latency:  prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "tendstead_http_request_duration_seconds", Help: "HTTP handler duration."}, []string{"method", "route"}),
		active:   prometheus.NewGauge(prometheus.GaugeOpts{Name: "tendstead_http_requests_in_flight", Help: "Active request handlers."}),
	}
	r.MustRegister(r.requests, r.latency, r.active, prometheus.NewGoCollector())
	return r
}

// Handler is for a private management mux only.
func (r *Registry) Handler() http.Handler {
	return promhttp.HandlerFor(r.Registry, promhttp.HandlerOpts{})
}

// Wrap instruments application requests. Keep probes on a separate mux.
// Only the registered ServeMux pattern is used, never a request URL.
func (r *Registry) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		method := req.Method
		switch method {
		case "GET", "HEAD", "PUT", "PATCH", "POST", "DELETE", "OPTIONS":
		default:
			method = "OTHER"
		}
		r.active.Inc()
		defer r.active.Dec()
		m := httpsnoop.CaptureMetrics(next, w, req)
		route := req.Pattern
		// ServeMux can synthesize a concrete path during redirection.
		// Discard it before inspecting the pattern, including CONNECT.
		if req.Method == "CONNECT" || (m.Code >= 300 && m.Code < 400) {
			route = "redirect_or_tunnel"
		}
		if _, path, ok := strings.Cut(route, " "); ok {
			route = path
		}
		if route == "" {
			route = "unmatched"
		}
		r.requests.WithLabelValues(method, route, strconv.Itoa(m.Code/100)+"xx").Inc()
		r.latency.WithLabelValues(method, route).Observe(m.Duration.Seconds())
	})
}
