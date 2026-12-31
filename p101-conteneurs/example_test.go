package orchestration_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p101-conteneurs"
)

func Example() {
	pods := []orchestration.Pod{
		{Name: "commandes-0", Node: "n1", Running: true},
		{Name: "commandes-1", Node: "n2", Running: false}, // n2 est tombé
		{Name: "commandes-2", Node: "n1", Running: true},
	}
	nodes := []orchestration.Node{
		{Name: "n1", FreeCPUm: 100}, {Name: "n3", FreeCPUm: 2000},
	}
	acts := orchestration.Reconcile("commandes", 4, 500, pods, nodes)
	for _, a := range acts {
		fmt.Println(a)
	}
	// Output:
	// supprimer commandes-1
	// lancer commandes-3 sur n3
	// lancer commandes-4 sur n3
}
