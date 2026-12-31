package priority_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p025-file-prioritaire"
)

func Example() {
	q := &priority.Queues{Every: 3}
	q.Push("newsletter-1", false)
	q.Push("newsletter-2", false)
	q.Push("ticket-ord-81", true) // a customer is waiting for their ticket
	q.Push("ticket-ord-82", true)
	q.Push("ticket-ord-83", true)
	for {
		m, ok := q.Pop()
		if !ok {
			break
		}
		fmt.Println(m)
	}
	// Output:
	// ticket-ord-81
	// ticket-ord-82
	// newsletter-1
	// ticket-ord-83
	// newsletter-2
}
