package ambassador_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p105-ambassadeur"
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

	amb := &ambassador.Ambassador{
		Endpoints: []string{down.URL, up.URL},
		Tries:     3, PerTry: time.Second,
		Client: http.DefaultClient,
		Log:    func(s string) { fmt.Println(s) },
	}
	code, err := amb.Get(context.Background(), "/payments/7")
	fmt.Println("response:", code, err)
	// Output:
	// attempt 1: status 503
	// response: 200 <nil>
}
