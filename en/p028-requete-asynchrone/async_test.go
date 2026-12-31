package async

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFlow(t *testing.T) {
	release := make(chan struct{})
	s := &Server{Work: func(id string) string { <-release; return "https://x/" + id + ".csv" }}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("POST", "/reports", nil))
	loc := rec.Header().Get("Location")
	if rec.Code != http.StatusAccepted || loc != "/reports/r1" {
		t.Fatal(rec.Code, loc)
	}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", loc, nil))
	if !strings.Contains(rec.Body.String(), "running") || rec.Header().Get("Retry-After") == "" {
		t.Fatal(rec.Body)
	}
	close(release)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		rec = httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest("GET", loc, nil))
		if strings.Contains(rec.Body.String(), "done") {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("never finished")
}

func TestUnknown(t *testing.T) {
	rec := httptest.NewRecorder()
	(&Server{}).ServeHTTP(rec, httptest.NewRequest("GET", "/reports/zz", nil))
	if rec.Code != 404 {
		t.Fatal(rec.Code)
	}
}
