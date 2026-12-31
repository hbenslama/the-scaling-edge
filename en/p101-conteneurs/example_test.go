package orchestration_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p101-conteneurs"
)

func Example() {
	pods := []orchestration.Pod{
		{Name: "orders-0", Node: "n1", Running: true},
		{Name: "orders-1", Node: "n2", Running: false}, // n2 went down
		{Name: "orders-2", Node: "n1", Running: true},
	}
	nodes := []orchestration.Node{
		{Name: "n1", FreeCPUm: 100}, {Name: "n3", FreeCPUm: 2000},
	}
	acts := orchestration.Reconcile("orders", 4, 500, pods, nodes)
	for _, a := range acts {
		fmt.Println(a)
	}
	// Output:
	// delete orders-1
	// start orders-3 on n3
	// start orders-4 on n3
}
