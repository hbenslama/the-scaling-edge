package priority_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p025-file-prioritaire"
)

func Example() {
	q := &priority.Queues{Every: 3}
	q.Push("newsletter-1", false)
	q.Push("newsletter-2", false)
	q.Push("billet-cmd-81", true) // un client attend son billet
	q.Push("billet-cmd-82", true)
	q.Push("billet-cmd-83", true)
	for {
		m, ok := q.Pop()
		if !ok {
			break
		}
		fmt.Println(m)
	}
	// Output:
	// billet-cmd-81
	// billet-cmd-82
	// newsletter-1
	// billet-cmd-83
	// newsletter-2
}
