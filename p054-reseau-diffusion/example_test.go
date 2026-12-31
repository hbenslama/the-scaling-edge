package cdn_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p054-reseau-diffusion"
)

func Example() {
	origin := func(p string) cdn.Response {
		if p == "/panier" {
			return cdn.Response{Body: "3 billets", CacheControl: "private"}
		}
		return cdn.Response{Body: "page", CacheControl: "public, s-maxage=60"}
	}
	paris := cdn.NewEdge(origin)
	for range 30_000 {
		paris.Get("/concerts/e42")
	}
	fmt.Println("30000 pages de concert :", paris.Misses, "à l'origine")
	for range 3 {
		paris.Get("/panier")
	}
	fmt.Println("3 paniers :", paris.Misses-1, "à l'origine")
	// Output:
	// 30000 pages de concert : 1 à l'origine
	// 3 paniers : 3 à l'origine
}
