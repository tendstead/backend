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

func TestListenerScope(t *testing.T) {
	for _, addr := range []string{"", "localhost:8080", ":8080", "0.0.0.0:8080", "[::]:8080", "192.0.2.1:8080"} {
		s := &http.Server{}
		Attach(s, addr)()
		if s.Handler != nil {
			t.Fatalf("enabled for %q", addr)
		}
	}
	s := &http.Server{Handler: http.NotFoundHandler()}
	stop, err := attach(s, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	w := httptest.NewRecorder()
	s.Handler.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	if w.Code != 404 {
		t.Fatal("metrics exposed on public listener")
	}
}

func TestRedirectPatternIsNeverExported(t *testing.T) {
	r := New()
	r.Wrap(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		req.Pattern = "/private/"
		w.WriteHeader(http.StatusTemporaryRedirect)
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/private", nil))
	w := httptest.NewRecorder()
	r.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	if strings.Contains(w.Body.String(), "/private") {
		t.Fatal("concrete redirect leaked")
	}
}
