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
	for _, want := range []string{"PORT invalide", "DATABASE_URL manquante", "SHUTDOWN_TIMEOUT : "} {
		if !strings.Contains(msg, want) {
			t.Errorf("message sans %q : %s", want, msg)
		}
	}
}

func TestPortOutOfRange(t *testing.T) {
	_, err := Load(env(map[string]string{"PORT": "70000", "DATABASE_URL": "x"}))
	if err == nil {
		t.Fatal("port 70000 accepté")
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
		time.Sleep(100 * time.Millisecond) // une requête lente en cours
		io.WriteString(w, "terminée")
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
	cancel() // SIGTERM pendant la requête
	if got := <-body; got != "terminée" {
		t.Fatalf("réponse = %q", got)
	}
	if err := <-served; err != nil {
		t.Fatal(err)
	}
}
