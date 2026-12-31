package metrics

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"time"
)

// Attach optionally instruments server before it starts and serves /metrics
// on a dedicated local or private IP. Call the returned function at shutdown.
// A disabled or unavailable endpoint leaves the application untouched.
func Attach(server *http.Server, address string) func() {
	if address == "" {
		return func() {}
	}
	closeMetrics, err := attach(server, address)
	if err != nil {
		slog.Warn("Private metrics listener unavailable", "event.name", "metrics.unavailable")
		return func() {}
	}
	return closeMetrics
}

func attach(server *http.Server, address string) (func(), error) {
	endpoint, err := netip.ParseAddrPort(address)
	if err != nil || (!endpoint.Addr().IsLoopback() && !endpoint.Addr().IsPrivate()) {
		return nil, errors.New("metrics requires a loopback or private IP and port")
	}
	ln, err := net.Listen("tcp", endpoint.String())
	if err != nil {
		return nil, err
	}
	reg := New()
	app := server.Handler
	if app == nil {
		app = http.DefaultServeMux
	}
	wrapped := reg.Wrap(app)
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz", "/readyz", "/api/health", "/api/ready", "/health/live", "/health/ready":
			app.ServeHTTP(w, r)
		default:
			wrapped.ServeHTTP(w, r)
		}
	})
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", reg.Handler())
	management := &http.Server{Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	go func() {
		if err := management.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Warn("Private metrics listener stopped", "event.name", "metrics.stopped")
		}
	}()
	return func() { _ = management.Close() }, nil
}
