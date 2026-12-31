package tracing_test

import (
	"fmt"
	"strings"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p112-tracage"
)

func Example() {
	tid := "4bf92f3577b34da6a3ce929d0e0e4736"
	h := tracing.Traceparent(tid, "00f067aa0ba902b7", true)
	t, parent, _ := tracing.Parse(h)
	fmt.Println(h)
	fmt.Println(t == tid, parent)

	ms := time.Millisecond
	spans := []tracing.Span{
		{ID: "a", Name: "order", Start: 0, End: 840 * ms},
		{ID: "b", Parent: "a", Name: "stock", Start: 10 * ms, End: 90 * ms},
		{ID: "c", Parent: "a", Name: "payment", Start: 100 * ms,
			End: 710 * ms},
		{ID: "d", Parent: "c", Name: "bank", Start: 110 * ms,
			End: 700 * ms},
		{ID: "e", Parent: "a", Name: "ticket", Start: 720 * ms,
			End: 830 * ms},
	}
	fmt.Println(strings.Join(tracing.Critical(spans, "a"), ", then "))
	// Output:
	// 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01
	// true 00f067aa0ba902b7
	// order 840 ms, then payment 610 ms, then bank 590 ms
}
