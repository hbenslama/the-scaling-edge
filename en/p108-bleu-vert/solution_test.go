package bluegreen

import (
	"fmt"
	"hash/fnv"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// Solution to the exercise of entry P108. Statement and explanation:
// solutions/, at the root of the repository.

// Weighted sends Percent% of customers to the new environment.
type Weighted struct {
	Old, New http.Handler
	Percent  atomic.Uint32
}

func (w *Weighted) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	h := fnv.New32a()
	h.Write([]byte(r.Header.Get("X-User-Id"))) // same customer, same environment
	if h.Sum32()%100 < w.Percent.Load() {
		w.New.ServeHTTP(rw, r)
		return
	}
	w.Old.ServeHTTP(rw, r)
}

func TestTenThenOneHundredPercent(t *testing.T) {
	say := func(s string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, s) })
	}
	w := &Weighted{Old: say("blue"), New: say("green")}
	green := func() map[string]bool {
		out := map[string]bool{}
		for i := range 2000 {
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("X-User-Id", fmt.Sprint("user-", i))
			rec := httptest.NewRecorder()
			w.ServeHTTP(rec, r)
			if rec.Body.String() == "green" {
				out[r.Header.Get("X-User-Id")] = true
			}
		}
		return out
	}
	w.Percent.Store(10)
	first := green()
	if len(first) < 140 || len(first) > 260 || !maps.Equal(first, green()) {
		t.Fatalf("%d", len(first))
	}
	w.Percent.Store(100)
	if n := len(green()); n != 2000 {
		t.Fatal(n)
	}
	w.Percent.Store(0) // rollback
	if n := len(green()); n != 0 {
		t.Fatal(n)
	}
}
