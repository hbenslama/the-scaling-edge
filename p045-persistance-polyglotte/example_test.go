package polyglot_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p045-persistance-polyglotte"
)

func Example() {
	idx := polyglot.NewIndex()
	// Alimenté par event.changed (P032), jamais écrit directement.
	idx.Put("e42", "Nuit du jazz, Opéra de Lyon")
	idx.Put("e43", "Carmen, Opéra Bastille")
	idx.Put("e44", "Jazz à Vienne")
	fmt.Println(idx.Search("opera"))
	fmt.Println(idx.Search("JAZZ lyon"))
	// Output:
	// [e42 e43]
	// [e42]
}
