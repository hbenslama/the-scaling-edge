package routing

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func named(n string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, n, " ", r.URL.Path)
	})
}

var table = Router{
	{Host: "partners.scena.io", Prefix: "/", Target: named("partners")},
	{Prefix: "/api/orders", Header: "X-Api-Version", Value: "2", Strip: true, Target: named("orders-v2")},
	{Prefix: "/api/orders", Strip: true, Target: named("orders-v1")},
	{Prefix: "/api/events", Strip: true, Target: named("catalog")},
}

func TestRouting(t *testing.T) {
	cases := []struct{ host, path, ver, want string }{
		{"scena.io", "/api/events/42", "", "catalog /42"},
		{"scena.io", "/api/orders/7", "", "orders-v1 /7"},
		{"scena.io", "/api/orders/7", "2", "orders-v2 /7"},
		{"scena.io", "/api/orders", "", "orders-v1 /"},
		{"partners.scena.io", "/api/events/1", "", "partners /api/events/1"},
		{"scena.io", "/internal/metrics", "", "404 page not found\n"},
	}
	for _, c := range cases {
		req := httptest.NewRequest("GET", c.path, nil)
		req.Host = c.host
		if c.ver != "" {
			req.Header.Set("X-Api-Version", c.ver)
		}
		rec := httptest.NewRecorder()
		table.ServeHTTP(rec, req)
		if rec.Body.String() != c.want {
			t.Errorf("%s%s v%s : %q", c.host, c.path, c.ver, rec.Body)
		}
	}
}
