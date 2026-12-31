package strangler_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	s "github.com/hbenslama/the-scaling-edge/p007-figuier-etrangleur"
)

func Example() {
	old := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "Billetel (PHP)")
	})
	neuf := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "Scena (Go)")
	})
	f := &s.Facade{Legacy: old, Modern: neuf,
		Key: func(r *http.Request) string { return r.Header.Get("X-User") }}

	f.Set([]s.Route{ // semaine 6 de la migration
		{Prefix: "/events", Percent: 100},  // catalogue : migré
		{Prefix: "/checkout", Percent: 10}, // achat : 10 % des clients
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
