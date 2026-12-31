package polyglot_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p045-persistance-polyglotte"
)

func Example() {
	idx := polyglot.NewIndex()
	// Fed by event.changed (P032), never written directly.
	idx.Put("e42", "Jazz Night, Opéra de Lyon")
	idx.Put("e43", "Carmen, Opéra Bastille")
	idx.Put("e44", "Jazz à Vienne")
	fmt.Println(idx.Search("opera"))
	fmt.Println(idx.Search("JAZZ lyon"))
	// Output:
	// [e42 e43]
	// [e42]
}
