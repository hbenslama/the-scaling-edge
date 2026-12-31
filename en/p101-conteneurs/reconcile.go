// Package orchestration implements the P101 Container Orchestration
// pattern from the book The Scaling Edge: the desired state is declared; a
// reconciliation loop compares the actual state and corrects the gap,
// endlessly.
// Tested companion code: go test -race ./...
package orchestration

import "fmt"

type Pod struct {
	Name, Node string
	Running    bool
}

type Node struct {
	Name     string
	FreeCPUm int // free millicores
}

// Reconcile returns the actions that bring the actual back to the desired.
func Reconcile(app string, replicas, cpuM int, pods []Pod,
	nodes []Node) []string {
	var acts []string
	alive := 0
	for _, p := range pods {
		if !p.Running {
			acts = append(acts, "delete "+p.Name) // ① a dead one is replaced
			continue
		}
		alive++
	}
	for i := alive; i < replicas; i++ { // ② some are missing: create them
		placed := false
		for n := range nodes {
			if nodes[n].FreeCPUm >= cpuM { // ③ a node with room
				nodes[n].FreeCPUm -= cpuM
				acts = append(acts, fmt.Sprintf("start %s-%d on %s",
					app, len(pods)+i-alive, nodes[n].Name))
				placed = true
				break
			}
		}
		if !placed {
			acts = append(acts, "pending: no free node") // ④
		}
	}
	return acts
}
