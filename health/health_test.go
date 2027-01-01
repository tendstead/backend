package health

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	for _, c := range []struct {
		check func(context.Context) error
		code  int
	}{{nil, 200}, {func(context.Context) error { return errors.New("secret") }, 503}, {func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }, 503}} {
		w := httptest.NewRecorder()
		Handler(time.Millisecond, c.check).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != c.code || strings.Contains(w.Body.String(), "secret") {
			t.Fatal(w.Code, w.Body)
		}
	}
}
