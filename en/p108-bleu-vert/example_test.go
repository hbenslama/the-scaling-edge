package bluegreen_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/hbenslama/the-scaling-edge/en/p108-bleu-vert"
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
	r := bluegreen.NewRouter(bluegreen.NewEnv("blue", ub),
		bluegreen.NewEnv("green", ug))
	front := httptest.NewServer(r)
	defer front.Close()

	get := func() string {
		resp, err := http.Get(front.URL + "/tickets")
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
	_ = r.Switch(http.DefaultClient) // rollback
	fmt.Println(r.Live(), get())
	// Output:
	// blue v41
	// green v42
	// blue v41
}
