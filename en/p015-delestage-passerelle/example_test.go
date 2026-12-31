package offload_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	o "github.com/hbenslama/the-scaling-edge/en/p015-delestage-passerelle"
)

func Example() {
	// The service only does its job: no TLS, no filtering, no gzip.
	admin := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "console seen by ", r.Header.Get("X-Forwarded-For"))
	})
	h := o.Chain(admin, o.AllowCIDR("10.20.0.0/16"), o.Forwarded, o.Gzip)

	for _, from := range []string{"10.20.4.7:51000", "198.51.100.3:443"} {
		req := httptest.NewRequest("GET", "/admin", nil)
		req.RemoteAddr = from
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		fmt.Println(rec.Code, rec.Body.String())
	}
	// Output:
	// 200 console seen by 10.20.4.7
	// 403 forbidden
}
