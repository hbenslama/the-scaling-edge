package crdt_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p050-crdt"
)

func Example() {
	paris, montreal := crdt.New("paris"), crdt.New("montreal")
	for range 3 {
		paris.Inc()
	}
	montreal.Inc()
	montreal.Inc()
	montreal.Dec() // une désinscription

	fmt.Println("avant fusion :", paris.Value(), montreal.Value())
	paris.Merge(montreal)
	montreal.Merge(paris)
	paris.Merge(montreal) // rejouer la fusion ne change rien
	fmt.Println("après fusion :", paris.Value(), montreal.Value())
	// Output:
	// avant fusion : 3 1
	// après fusion : 4 4
}
