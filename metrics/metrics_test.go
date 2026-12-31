package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsolated(t *testing.T) {
	a, b := New(), New()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) { w.(http.Flusher).Flush() })
	a.Wrap(mux).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/items/secret?x=private", nil))
	for _, r := range []*Registry{a, b} {
		w := httptest.NewRecorder()
		r.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
		body := w.Body.String()
		if strings.Contains(body, "secret") || strings.Contains(body, "private") || strings.Contains(body, "/items/{id}") != (r == a) {
			t.Fatal("route leaked or not recorded")
		}
	}
}
