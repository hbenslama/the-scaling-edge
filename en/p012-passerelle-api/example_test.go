package gateway_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	gw "github.com/hbenslama/the-scaling-edge/en/p012-passerelle-api"
)

func Example() {
	orders := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "orders of ", r.Header.Get("X-User-Id"))
	})
	verify := func(_ context.Context, tok string) (string, error) {
		if tok == "token-alice" { // in production: a verified JWT (P081)
			return "alice", nil
		}
		return "", errors.New("denied")
	}
	g := gw.Gateway{Verify: verify, Routes: []gw.Route{
		{Prefix: "/orders", Upstream: orders, Timeout: 2 * time.Second},
	}}
	for _, tok := range []string{"token-alice", ""} {
		req := httptest.NewRequest("GET", "/orders/me", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("X-User-Id", "admin") // impersonation attempt
		rec := httptest.NewRecorder()
		g.ServeHTTP(rec, req)
		fmt.Println(rec.Code, rec.Body.String())
	}
	// Output:
	// 200 orders of alice
	// 401 unauthenticated
}
