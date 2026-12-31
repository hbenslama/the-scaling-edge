package bleuvert_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/hbenslama/the-scaling-edge/p108-bleu-vert"
)

func server(version string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, version)
		}))
}

func Example() {
	blue, green := server("v41"), server("v42")
	defer blue.Close()
	defer green.Close()
	ub, _ := url.Parse(blue.URL)
	ug, _ := url.Parse(green.URL)
	r := bleuvert.NewRouter(bleuvert.NewEnv("bleu", ub),
		bleuvert.NewEnv("vert", ug))
	front := httptest.NewServer(r)
	defer front.Close()

	get := func() string {
		resp, err := http.Get(front.URL + "/billets")
		if err != nil {
			return err.Error()
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return string(b)
	}
	fmt.Println(r.Live(), get())
	_ = r.Switch(http.DefaultClient) // mise en production
	fmt.Println(r.Live(), get())
	_ = r.Switch(http.DefaultClient) // retour arrière
	fmt.Println(r.Live(), get())
	// Output:
	// bleu v41
	// vert v42
	// bleu v41
}
