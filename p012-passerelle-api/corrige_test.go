package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P012. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Quota : au plus Max requêtes par minute et par client.
type Quota struct {
	Max  int
	Now  func() time.Time
	mu   sync.Mutex
	min  int64
	used map[string]int
}

func (q *Quota) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		now := q.Now()
		q.mu.Lock()
		if m := now.Unix() / 60; q.used == nil || m != q.min {
			q.min, q.used = m, map[string]int{} // ① nouvelle minute, compteurs à zéro
		}
		q.used[r.Header.Get("X-User-Id")]++ // ② identité posée par la passerelle
		over := q.used[r.Header.Get("X-User-Id")] > q.Max
		q.mu.Unlock()
		if over {
			w.Header().Set("Retry-After", strconv.FormatInt(60-now.Unix()%60, 10))
			http.Error(w, "quota", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func TestQuotaPerClient(t *testing.T) {
	now := time.Date(2027, 3, 1, 12, 0, 15, 0, time.UTC)
	q := &Quota{Max: 60, Now: func() time.Time { return now }}
	g := Gateway{
		Verify: func(_ context.Context, tok string) (string, error) { return tok, nil },
		Routes: []Route{{Prefix: "/", Timeout: time.Second, Upstream: q.Wrap(
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))}},
	}
	call := func(user string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/orders", nil)
		r.Header.Set("Authorization", "Bearer "+user)
		rec := httptest.NewRecorder()
		g.ServeHTTP(rec, r)
		return rec
	}
	for i := range 60 {
		if rec := call("alice"); rec.Code != 200 {
			t.Fatalf("requête %d: %d", i+1, rec.Code)
		}
	}
	if rec := call("alice"); rec.Code != 429 || rec.Header().Get("Retry-After") != "45" {
		t.Fatalf("61: %d %v", rec.Code, rec.Header())
	}
	if rec := call("bob"); rec.Code != 200 {
		t.Fatal("bob ne doit pas payer pour alice")
	}
	now = now.Add(time.Minute)
	if rec := call("alice"); rec.Code != 200 {
		t.Fatal("le quota repart à la minute suivante")
	}
}
