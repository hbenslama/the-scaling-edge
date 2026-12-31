package crdt_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p050-crdt"
)

func Example() {
	paris, montreal := crdt.New("paris"), crdt.New("montreal")
	for range 3 {
		paris.Inc()
	}
	montreal.Inc()
	montreal.Inc()
	montreal.Dec() // one sign-off

	fmt.Println("before merge:", paris.Value(), montreal.Value())
	paris.Merge(montreal)
	montreal.Merge(paris)
	paris.Merge(montreal) // replaying the merge changes nothing
	fmt.Println("after merge:", paris.Value(), montreal.Value())
	// Output:
	// before merge: 3 1
	// after merge: 4 4
}
