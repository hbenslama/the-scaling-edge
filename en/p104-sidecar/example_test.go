package sidecar_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p104-sidecar"
)

func Example() {
	// The application knows nothing about logs or timeouts.
	app := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/tickets/slow" {
				time.Sleep(200 * time.Millisecond)
			}
			fmt.Fprint(w, r.Header.Get("X-Request-Id"))
		}))
	defer app.Close()
	u, _ := url.Parse(app.URL)
	car := httptest.NewServer(sidecar.New(u, 50*time.Millisecond, os.Stdout))
	defer car.Close()

	for _, p := range []string{"/tickets/42", "/tickets/slow"} {
		resp, err := http.Get(car.URL + p)
		if err == nil {
			resp.Body.Close()
		}
	}
	// Output:
	// id=req-1 method=GET path=/tickets/42 status=200
	// id=req-2 method=GET path=/tickets/slow status=504
}
