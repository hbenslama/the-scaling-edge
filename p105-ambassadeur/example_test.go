package ambassadeur_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/hbenslama/the-scaling-edge/p105-ambassadeur"
)

func Example() {
	down := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
	defer down.Close()
	up := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, "ok")
		}))
	defer up.Close()

	amb := &ambassadeur.Ambassador{
		Endpoints: []string{down.URL, up.URL},
		Tries:     3, PerTry: time.Second,
		Client: http.DefaultClient,
		Log:    func(s string) { fmt.Println(s) },
	}
	code, err := amb.Get(context.Background(), "/paiements/7")
	fmt.Println("réponse :", code, err)
	// Output:
	// tentative 1 : statut 503
	// réponse : 200 <nil>
}
