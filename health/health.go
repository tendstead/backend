// Package health provides minimal JSON probes with no dependency details.
package health

import (
	"context"
	"io"
	"net/http"
	"time"
)

// Handler checks liveness when check is nil. A readiness check must respect
// context cancellation. Never run inference or other expensive work in a probe.
func Handler(timeout time.Duration, check func(context.Context) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if check != nil {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()
			if check(ctx) != nil || ctx.Err() != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				io.WriteString(w, `{"status":"unavailable"}`)
				return
			}
		}
		io.WriteString(w, `{"status":"ok"}`)
	})
}
