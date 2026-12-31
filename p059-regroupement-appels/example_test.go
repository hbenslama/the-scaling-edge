package batch_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p059-regroupement-appels"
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
	// L'écran « Mes billets » : 50 billets, 7 concerts différents.
	var vals []*batch.Value
	for i := range 50 {
		vals = append(vals, l.Load(fmt.Sprint("e", i%7)))
	}
	l.Dispatch()
	fmt.Println("50 chargements :", l.Calls, "requête,", keys, "clés")
	fmt.Println(vals[8].V)
	// Output:
	// 50 chargements : 1 requête, 7 clés
	// concert e1
}
