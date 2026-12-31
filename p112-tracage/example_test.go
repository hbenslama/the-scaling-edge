package tracage_test

import (
	"fmt"
	"strings"
	"time"

	"github.com/hbenslama/the-scaling-edge/p112-tracage"
)

func Example() {
	tid := "4bf92f3577b34da6a3ce929d0e0e4736"
	h := tracage.Traceparent(tid, "00f067aa0ba902b7", true)
	t, parent, _ := tracage.Parse(h)
	fmt.Println(h)
	fmt.Println(t == tid, parent)

	ms := time.Millisecond
	spans := []tracage.Span{
		{ID: "a", Name: "commande", Start: 0, End: 840 * ms},
		{ID: "b", Parent: "a", Name: "stock", Start: 10 * ms, End: 90 * ms},
		{ID: "c", Parent: "a", Name: "paiement", Start: 100 * ms,
			End: 710 * ms},
		{ID: "d", Parent: "c", Name: "banque", Start: 110 * ms,
			End: 700 * ms},
		{ID: "e", Parent: "a", Name: "billet", Start: 720 * ms,
			End: 830 * ms},
	}
	fmt.Println(strings.Join(tracage.Critical(spans, "a"), ", puis "))
	// Output:
	// 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01
	// true 00f067aa0ba902b7
	// commande 840 ms, puis paiement 610 ms, puis banque 590 ms
}
