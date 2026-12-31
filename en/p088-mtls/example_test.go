package mtls_test

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/hbenslama/the-scaling-edge/en/p088-mtls"
)

func Example() {
	authority := newCA()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "refunded")
		}))
	srv.TLS = mtls.ServerConfig(authority.pool,
		authority.issue("spiffe://scena/refunds", 2),
		[]string{"spiffe://scena/orders"})
	srv.StartTLS()
	defer srv.Close()

	call := func(name string, cert *tls.Certificate) {
		cfg := &tls.Config{RootCAs: authority.pool}
		if cert != nil {
			cfg.Certificates = []tls.Certificate{*cert}
		}
		c := &http.Client{Transport: &http.Transport{TLSClientConfig: cfg}}
		res, err := c.Get(srv.URL)
		if err != nil {
			fmt.Println(name, ": refused")
			return
		}
		res.Body.Close()
		fmt.Println(name, ":", res.StatusCode)
	}
	orders := authority.issue("spiffe://scena/orders", 3)
	recos := authority.issue("spiffe://scena/recommendations", 4)
	call("orders", &orders)
	call("recommendations", &recos)
	call("without a certificate", nil)
	// Output:
	// orders : 200
	// recommendations : refused
	// without a certificate : refused
}
