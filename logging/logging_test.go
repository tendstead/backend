package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestSafe(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "test", "v1", slog.LevelInfo)
	l.Debug("ignored")
	l.With("token", "secret").Info("done", "event.name", "job.completed", "body", "secret", slog.Group("component", "raw", "secret"))
	if strings.Contains(buf.String(), "secret") || strings.Contains(buf.String(), "ignored") || !strings.Contains(buf.String(), "job.completed") {
		t.Fatal(buf.String())
	}
}
