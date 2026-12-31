package routing_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	rt "github.com/hbenslama/the-scaling-edge/en/p016-routage-passerelle"
)

func svc(name string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s receives %s", name, r.URL.Path)
	})
}

func Example() {
	table := rt.Router{
		{Prefix: "/api/orders", Header: "X-Api-Version", Value: "2",
			Strip: true, Target: svc("orders-v2")},
		{Prefix: "/api/orders", Strip: true, Target: svc("orders-v1")},
		{Prefix: "/api/events", Strip: true, Target: svc("catalog")},
	}
	for _, c := range []struct{ path, version string }{
		{"/api/events/42", ""}, {"/api/orders/7", ""}, {"/api/orders/7", "2"},
	} {
		req := httptest.NewRequest("GET", c.path, nil)
		req.Header.Set("X-Api-Version", c.version)
		rec := httptest.NewRecorder()
		table.ServeHTTP(rec, req)
		fmt.Println(rec.Body.String())
	}
	// Output:
	// catalog receives /42
	// orders-v1 receives /7
	// orders-v2 receives /7
}
