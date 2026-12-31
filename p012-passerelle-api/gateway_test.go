package gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func echo() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "user=%s id=%s", r.Header.Get("X-User-Id"),
			r.Header.Get("X-Request-Id"))
	})
}

func slow(d time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(d):
			fmt.Fprint(w, "fini")
		case <-r.Context().Done():
		}
	})
}

func verify(_ context.Context, tok string) (string, error) {
	if tok == "good" {
		return "u-42", nil
	}
	return "", errors.New("jeton invalide")
}

func gw() Gateway {
	return Gateway{Verify: verify, Routes: []Route{
		{Prefix: "/events", Upstream: echo(), Public: true, Timeout: time.Second},
		{Prefix: "/orders", Upstream: echo(), Timeout: time.Second},
		{Prefix: "/reports", Upstream: slow(time.Second), Timeout: 20 * time.Millisecond},
	}}
}

func do(path, auth string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	gw().ServeHTTP(rec, req)
	return rec
}

func TestRules(t *testing.T) {
	cases := []struct {
		name, path, auth string
		hdr              map[string]string
		code             int
		body             string
	}{
		{"public sans jeton", "/events/1", "", nil, 200, "user= "},
		{"privé sans jeton", "/orders/1", "", nil, 401, ""},
		{"jeton invalide", "/orders/1", "bad", nil, 401, ""},
		{"jeton valide", "/orders/1", "good", nil, 200, "user=u-42 "},
		{"usurpation d'identité", "/events/1", "", map[string]string{"X-User-Id": "admin"}, 200, "user= "},
		{"route inconnue", "/admin", "good", nil, 404, ""},
		{"identifiant conservé", "/events", "", map[string]string{"X-Request-Id": "abc"}, 200, "user= id=abc"},
	}
	for _, c := range cases {
		rec := do(c.path, c.auth, c.hdr)
		if rec.Code != c.code {
			t.Errorf("%s : code %d", c.name, rec.Code)
		}
		if c.body != "" && len(rec.Body.String()) < len(c.body) || c.body != "" && rec.Body.String()[:len(c.body)] != c.body {
			t.Errorf("%s : corps %q", c.name, rec.Body)
		}
		if rec.Header().Get("X-Request-Id") == "" && c.code != 404 {
			t.Errorf("%s : pas d'identifiant", c.name)
		}
	}
}

func TestTimeout(t *testing.T) {
	start := time.Now()
	rec := do("/reports", "good", nil)
	if rec.Code != http.StatusServiceUnavailable || time.Since(start) > 500*time.Millisecond {
		t.Fatalf("code %d après %v", rec.Code, time.Since(start))
	}
}
