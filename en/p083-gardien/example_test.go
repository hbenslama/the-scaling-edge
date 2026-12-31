package gatekeeper_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	gk "github.com/hbenslama/the-scaling-edge/en/p083-gardien"
)

func Example() {
	trusted := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "created, internal header cleared: ",
			r.Header.Get("X-Internal-User") == "")
	})
	rules := gk.Rules{MaxBody: 1024,
		Allowed: map[string][]string{"/orders": {"GET", "POST"}}}
	g := gk.Gate(rules, trusted)

	try := func(method, path, body string) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer x")
		req.Header.Set("X-Internal-User", "admin")
		rec := httptest.NewRecorder()
		g.ServeHTTP(rec, req)
		out := strings.TrimSpace(rec.Body.String())
		fmt.Println(method, path, rec.Code, out)
	}
	try("POST", "/orders", `{"seats":2}`)
	try("DELETE", "/orders/1", "")
	try("POST", "/orders", strings.Repeat("x", 5000))
	// Output:
	// POST /orders 200 created, internal header cleared: true
	// DELETE /orders/1 405 forbidden
	// POST /orders 413 too large
}
