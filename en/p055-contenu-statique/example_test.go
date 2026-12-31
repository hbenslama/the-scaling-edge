package static_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p055-contenu-statique"
)

func Example() {
	v1 := static.Fingerprint("app.js", []byte("console.log(1)"))
	v2 := static.Fingerprint("app.js", []byte("console.log(2)"))
	fmt.Println(v1 != v2, len(v1))
	fmt.Println(static.CacheControl(v1))
	fmt.Println(static.CacheControl("index.html"))
	// Output:
	// true 15
	// public, max-age=31536000, immutable
	// no-cache
}
