package cdn_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p054-reseau-diffusion"
)

func Example() {
	origin := func(p string) cdn.Response {
		if p == "/cart" {
			return cdn.Response{Body: "3 tickets", CacheControl: "private"}
		}
		return cdn.Response{Body: "page", CacheControl: "public, s-maxage=60"}
	}
	paris := cdn.NewEdge(origin)
	for range 30_000 {
		paris.Get("/concerts/e42")
	}
	fmt.Println("30000 concert pages:", paris.Misses, "to the origin")
	for range 3 {
		paris.Get("/cart")
	}
	fmt.Println("3 carts:", paris.Misses-1, "to the origin")
	// Output:
	// 30000 concert pages: 1 to the origin
	// 3 carts: 3 to the origin
}
