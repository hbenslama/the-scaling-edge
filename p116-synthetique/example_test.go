package synthetique_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/hbenslama/the-scaling-edge/p116-synthetique"
)

func Example() {
	site := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/spectacles":
				fmt.Fprint(w, "<h1>Spectacles</h1>")
			case "/panier":
				fmt.Fprint(w, "panier vide") // le bouton a disparu
			}
		}))
	defer site.Close()
	steps := []synthetique.Step{
		{Path: "/spectacles", Want: "Spectacles", Max: time.Second},
		{Path: "/panier", Want: "Payer", Max: time.Second},
	}
	err := synthetique.Probe(http.DefaultClient, site.URL, steps)
	fmt.Println("paris :", err)
	fmt.Println(synthetique.Decide(map[string]error{
		"paris": err, "francfort": err, "dublin": nil}, 2))
	// Output:
	// paris : /panier : "Payer" absent
	// alerte : 2 régions sur 3 en échec
}
