package timeout

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P061. Énoncé et explication :
// corriges/, à la racine du dépôt.

const header = "X-Request-Deadline"

// Send écrit l'échéance absolue du contexte, en millisecondes Unix.
func Send(ctx context.Context, h http.Header) {
	if dl, ok := ctx.Deadline(); ok {
		h.Set(header, strconv.FormatInt(dl.UnixMilli(), 10))
	}
}

// Receive fixe le contexte au plus court : échéance reçue ou délai du service.
func Receive(limit time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dl := time.Now().Add(limit)
		if ms, err := strconv.ParseInt(r.Header.Get(header), 10, 64); err == nil {
			if up := time.UnixMilli(ms); up.Before(dl) {
				dl = up // jamais plus long que notre propre délai
			}
		}
		ctx, cancel := context.WithDeadline(r.Context(), dl)
		defer cancel()
		if ctx.Err() != nil {
			http.Error(w, "deadline exceeded", http.StatusGatewayTimeout)
			return // inutile de travailler pour un client déjà parti
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func TestDeadlineTravels(t *testing.T) {
	var left time.Duration
	h := Receive(2*time.Second, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		dl, _ := r.Context().Deadline()
		left = time.Until(dl)
	}))
	call := func(budget time.Duration) int {
		r := httptest.NewRequest("GET", "/", nil)
		if budget != 0 {
			ctx, cancel := context.WithTimeout(context.Background(), budget)
			defer cancel()
			Send(ctx, r.Header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Code
	}
	for _, c := range []struct{ budget, min, max time.Duration }{
		{500 * time.Millisecond, 100 * time.Millisecond, 500 * time.Millisecond},
		{time.Minute, time.Second, 2 * time.Second},
		{0, time.Second, 2 * time.Second},
	} {
		if call(c.budget); left < c.min || left > c.max {
			t.Errorf("%v: %v", c.budget, left)
		}
	}
	if code := call(-time.Second); code != http.StatusGatewayTimeout {
		t.Fatalf("échéance passée: %d", code)
	}
}
