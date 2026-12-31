package strangler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func named(name string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, name)
	})
}

func facade() *Facade {
	return &Facade{
		Legacy: named("legacy"), Modern: named("modern"),
		Key: func(r *http.Request) string { return r.Header.Get("X-User") },
	}
}

func get(f *Facade, path, user string) string {
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("X-User", user)
	rec := httptest.NewRecorder()
	f.ServeHTTP(rec, req)
	if rec.Header().Get("X-Served-By") != rec.Body.String() {
		panic("inconsistent header")
	}
	return rec.Body.String()
}

func TestUnmigratedRoutesGoToLegacy(t *testing.T) {
	f := facade()
	f.Set([]Route{{"/api/events", 100}})
	if got := get(f, "/api/orders/1", "u1"); got != "legacy" {
		t.Fatal(got)
	}
	if got := get(f, "/api/events/9", "u1"); got != "modern" {
		t.Fatal(got)
	}
}

func TestLongestPrefixWins(t *testing.T) {
	f := facade()
	f.Set([]Route{{"/api", 100}, {"/api/refunds", 0}})
	if got := get(f, "/api/refunds/3", "u1"); got != "legacy" {
		t.Fatal(got)
	}
}

func TestPercentIsStableAndRoughlyRight(t *testing.T) {
	f := facade()
	f.Set([]Route{{"/api/events", 20}})
	modern := 0
	for i := range 10000 {
		u := fmt.Sprintf("user-%d", i)
		first := get(f, "/api/events", u)
		if get(f, "/api/events", u) != first {
			t.Fatal("the same client switches systems")
		}
		if first == "modern" {
			modern++
		}
	}
	if modern < 1700 || modern > 2300 {
		t.Fatalf("share of the new system = %d / 10000", modern)
	}
}

func TestRollbackAndConcurrentSet(t *testing.T) {
	f := facade()
	f.Set([]Route{{"/api/events", 100}})
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			get(f, "/api/events", fmt.Sprint(i))
		}()
	}
	f.Set([]Route{{"/api/events", 0}})
	wg.Wait()
	if got := get(f, "/api/events", "u1"); got != "legacy" {
		t.Fatal(got)
	}
}
