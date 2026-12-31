package batch_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p059-regroupement-appels"
)

func Example() {
	keys := 0
	l := batch.New(func(ids []string) map[string]string {
		keys = len(ids)
		out := map[string]string{}
		for _, id := range ids {
			out[id] = "concert " + id
		}
		return out
	})
	// The "My tickets" screen: 50 tickets, 7 different concerts.
	var vals []*batch.Value
	for i := range 50 {
		vals = append(vals, l.Load(fmt.Sprint("e", i%7)))
	}
	l.Dispatch()
	fmt.Println("50 loads:", l.Calls, "query,", keys, "keys")
	fmt.Println(vals[8].V)
	// Output:
	// 50 loads: 1 query, 7 keys
	// concert e1
}
