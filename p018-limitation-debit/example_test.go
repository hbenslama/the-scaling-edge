package ratelimit_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	rl "github.com/hbenslama/the-scaling-edge/p018-limitation-debit"
)

func Example() {
	// Offre « partenaire standard » : 5 requêtes par seconde, rafale de 3.
	l := rl.New(5, 3)
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "places restantes : 412")
	})
	byKey := func(r *http.Request) string { return r.Header.Get("X-Api-Key") }
	h := l.Middleware(byKey, api)

	for i := range 4 {
		req := httptest.NewRequest("GET", "/availability/e42", nil)
		req.Header.Set("X-Api-Key", "revendeur-17")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		fmt.Printf("%d : %d %q\n", i+1, rec.Code,
			rec.Header().Get("Retry-After"))
	}
	// Output:
	// 1 : 200 ""
	// 2 : 200 ""
	// 3 : 200 ""
	// 4 : 429 "1"
}
