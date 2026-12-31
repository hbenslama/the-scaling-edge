package sidecar_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"time"

	"github.com/hbenslama/the-scaling-edge/p104-sidecar"
)

func Example() {
	// L'application ne sait rien des journaux ni des délais.
	app := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/billets/lent" {
				time.Sleep(200 * time.Millisecond)
			}
			fmt.Fprint(w, r.Header.Get("X-Request-Id"))
		}))
	defer app.Close()
	u, _ := url.Parse(app.URL)
	car := httptest.NewServer(sidecar.New(u, 50*time.Millisecond, os.Stdout))
	defer car.Close()

	for _, p := range []string{"/billets/42", "/billets/lent"} {
		resp, err := http.Get(car.URL + p)
		if err == nil {
			resp.Body.Close()
		}
	}
	// Output:
	// id=req-1 méthode=GET chemin=/billets/42 statut=200
	// id=req-2 méthode=GET chemin=/billets/lent statut=504
}
