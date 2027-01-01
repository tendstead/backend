// Package logging emits structured operational logs. Use constant messages
// and event names. Never interpolate user input or provider errors.
package logging

import (
	"io"
	"log/slog"
)

// New returns an isolated JSON logger. Unknown attributes are discarded.
// Allowed string values must be safe classifications supplied by the caller.
func New(w io.Writer, service, version string, level slog.Level) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
		if len(groups) > 0 {
			return slog.Attr{}
		}
		switch a.Key {
		case slog.TimeKey:
			if a.Value.Kind() == slog.KindTime {
				return slog.Time(a.Key, a.Value.Time().UTC())
			}
		case slog.LevelKey:
			if _, ok := a.Value.Any().(slog.Level); ok {
				return a
			}
		case slog.MessageKey, "service.name", "service.version", "component", "event.name", "result", "error.type", "error.code":
			if a.Value.Kind() == slog.KindString {
				return a
			}
		case "duration_ms", "retry_count", "http.response.status_code":
			if a.Value.Kind() == slog.KindInt64 || a.Value.Kind() == slog.KindUint64 {
				return a
			}
		}
		return slog.Attr{}
	}})
	return slog.New(h).With("service.name", service, "service.version", version)
}
