package shed

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReserve(t *testing.T) {
	s := &Shedder{Max: 10, Reserve: 0.2}
	var dones []func()
	for range 8 {
		d, ok := s.Admit(false)
		if !ok {
			t.Fatal("refus avant 80 %")
		}
		dones = append(dones, d)
	}
	if _, ok := s.Admit(false); ok {
		t.Fatal("non critique admis dans la réserve")
	}
	for range 2 {
		d, ok := s.Admit(true)
		if !ok {
			t.Fatal("critique refusé dans la réserve")
		}
		dones = append(dones, d)
	}
	if _, ok := s.Admit(true); ok {
		t.Fatal("plafond dépassé")
	}
	for _, d := range dones {
		d()
	}
	if s.inflight != 0 {
		t.Fatal(s.inflight)
	}
}

func TestStaleRequest(t *testing.T) {
	s := &Shedder{Max: 10}
	h := s.Middleware(func(*http.Request) bool { return false }, time.Second,
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-Start", time.Now().Add(-5*time.Second).Format(time.RFC3339Nano))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 503 {
		t.Fatal(rec.Code)
	}
}
