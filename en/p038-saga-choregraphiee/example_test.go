package choreo_test

import (
	"fmt"
	"strings"

	"github.com/hbenslama/the-scaling-edge/en/p038-saga-choregraphiee"
)

func Example() {
	b := choreo.NewBus()
	choreo.Wire(b, func(order string) bool { return order != "ord-82" })
	for _, o := range []string{"ord-81", "ord-82"} {
		b.Trace = nil
		b.Publish(choreo.Event{Type: "order.placed", Order: o})
		b.Drain()
		fmt.Println(o)
		fmt.Println("  ", strings.Join(b.Trace, " → "))
	}
	// Output:
	// ord-81
	//    order.placed → seats.reserved → payment.succeeded → tickets.issued
	// ord-82
	//    order.placed → seats.reserved → payment.failed → seats.released
}
