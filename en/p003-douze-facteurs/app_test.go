package twelve

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadWithDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"DATABASE_URL": "postgres://db/scena"}))
	if err != nil || c.Port != 8080 || c.Shutdown != 20*time.Second {
		t.Fatalf("c = %+v, err = %v", c, err)
	}
}

func TestLoadReportsAllErrorsAtOnce(t *testing.T) {
	_, err := Load(env(map[string]string{"PORT": "abc", "SHUTDOWN_TIMEOUT": "vite"}))
	msg := err.Error()
	for _, want := range []string{"invalid PORT", "missing DATABASE_URL", "SHUTDOWN_TIMEOUT: "} {
		if !strings.Contains(msg, want) {
			t.Errorf("message without %q: %s", want, msg)
		}
	}
}

func TestPortOutOfRange(t *testing.T) {
	_, err := Load(env(map[string]string{"PORT": "70000", "DATABASE_URL": "x"}))
	if err == nil {
		t.Fatal("port 70000 accepted")
	}
}

func TestServeFinishesInFlightRequestsOnShutdown(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(100 * time.Millisecond) // a slow request in flight
		io.WriteString(w, "done")
	})
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, l, h, 2*time.Second) }()

	body := make(chan string, 1)
	go func() {
		resp, err := http.Get("http://" + l.Addr().String())
		if err != nil {
			body <- err.Error()
			return
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		body <- string(b)
	}()
	<-started
	cancel() // SIGTERM during the request
	if got := <-body; got != "done" {
		t.Fatalf("response = %q", got)
	}
	if err := <-served; err != nil {
		t.Fatal(err)
	}
}
