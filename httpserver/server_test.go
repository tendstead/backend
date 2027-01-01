package httpserver

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if !errors.Is(Run(ctx, &http.Server{}, time.Second), context.Canceled) {
		t.Fatal("pre-cancelled server started")
	}
	if Run(t.Context(), &http.Server{Addr: "invalid"}, time.Second) == nil {
		t.Fatal("lost listener error")
	}
}
func TestDrain(t *testing.T) {
	for _, grace := range []time.Duration{time.Second, 0} {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		entered, finish := make(chan struct{}), make(chan struct{})
		server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(entered)
			select {
			case <-finish:
				w.WriteHeader(204)
			case <-r.Context().Done():
			}
		})}
		done := make(chan error, 1)
		go func() { done <- serve(ctx, server, ln, grace) }()
		response := make(chan int, 1)
		go func() {
			client := http.Client{Timeout: 3 * time.Second}
			res, e := client.Get("http://" + ln.Addr().String())
			if e != nil {
				response <- 0
				return
			}
			res.Body.Close()
			response <- res.StatusCode
		}()
		select {
		case <-entered:
		case <-time.After(3 * time.Second):
			cancel()
			t.Fatal("request did not start")
		}
		cancel()
		if grace > 0 {
			close(finish)
		}
		select {
		case err := <-done:
			if grace > 0 && (err != nil || <-response != 204) {
				t.Fatal("failed to drain", err)
			}
			if grace == 0 && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("expected timeout", err)
			}
		case <-time.After(4 * time.Second):
			t.Fatal("server did not stop")
		}
	}
}
