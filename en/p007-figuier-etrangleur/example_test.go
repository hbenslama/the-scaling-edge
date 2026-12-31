package strangler_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	s "github.com/hbenslama/the-scaling-edge/en/p007-figuier-etrangleur"
)

func Example() {
	old := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "Billetel (PHP)")
	})
	modern := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "Scena (Go)")
	})
	f := &s.Facade{Legacy: old, Modern: modern,
		Key: func(r *http.Request) string { return r.Header.Get("X-User") }}

	f.Set([]s.Route{ // week 6 of the migration
		{Prefix: "/events", Percent: 100},  // catalog: migrated
		{Prefix: "/checkout", Percent: 10}, // checkout: 10% of clients
	})
	for _, p := range []string{"/events/42", "/checkout", "/account"} {
		req := httptest.NewRequest("GET", p, nil)
		req.Header.Set("X-User", "client-7")
		rec := httptest.NewRecorder()
		f.ServeHTTP(rec, req)
		fmt.Printf("%-10s -> %s\n", p, rec.Body)
	}
	// Output:
	// /events/42 -> Scena (Go)
	// /checkout  -> Billetel (PHP)
	// /account   -> Billetel (PHP)
}
