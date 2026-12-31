package synthetic_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p116-synthetique"
)

func Example() {
	site := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/shows":
				fmt.Fprint(w, "<h1>Shows</h1>")
			case "/cart":
				fmt.Fprint(w, "cart empty") // the button has disappeared
			}
		}))
	defer site.Close()
	steps := []synthetic.Step{
		{Path: "/shows", Want: "Shows", Max: time.Second},
		{Path: "/cart", Want: "Pay", Max: time.Second},
	}
	err := synthetic.Probe(http.DefaultClient, site.URL, steps)
	fmt.Println("paris:", err)
	fmt.Println(synthetic.Decide(map[string]error{
		"paris": err, "frankfurt": err, "dublin": nil}, 2))
	// Output:
	// paris: /cart: "Pay" missing
	// alert: 2 regions out of 3 failing
}
