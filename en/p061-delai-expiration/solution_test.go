package timeout

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// Solution to the exercise of entry P061. Statement and explanation:
// solutions/, at the root of the repository.

const header = "X-Request-Deadline"

// Send writes the context's absolute deadline, in Unix milliseconds.
func Send(ctx context.Context, h http.Header) {
	if dl, ok := ctx.Deadline(); ok {
		h.Set(header, strconv.FormatInt(dl.UnixMilli(), 10))
	}
}

// Receive sets the context to the shorter one: received deadline or service timeout.
func Receive(limit time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dl := time.Now().Add(limit)
		if ms, err := strconv.ParseInt(r.Header.Get(header), 10, 64); err == nil {
			if up := time.UnixMilli(ms); up.Before(dl) {
				dl = up // never longer than our own timeout
			}
		}
		ctx, cancel := context.WithDeadline(r.Context(), dl)
		defer cancel()
		if ctx.Err() != nil {
			http.Error(w, "deadline exceeded", http.StatusGatewayTimeout)
			return // no point working for a client already gone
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
		t.Fatalf("deadline passed: %d", code)
	}
}
