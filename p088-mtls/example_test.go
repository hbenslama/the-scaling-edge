package mtls_test

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/hbenslama/the-scaling-edge/p088-mtls"
)

func Example() {
	authority := newCA()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "remboursé")
		}))
	srv.TLS = mtls.ServerConfig(authority.pool,
		authority.issue("spiffe://scena/remboursements", 2),
		[]string{"spiffe://scena/commandes"})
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
			fmt.Println(name, ": refusé")
			return
		}
		res.Body.Close()
		fmt.Println(name, ":", res.StatusCode)
	}
	orders := authority.issue("spiffe://scena/commandes", 3)
	recos := authority.issue("spiffe://scena/recommandations", 4)
	call("commandes", &orders)
	call("recommandations", &recos)
	call("sans certificat", nil)
	// Output:
	// commandes : 200
	// recommandations : refusé
	// sans certificat : refusé
}
