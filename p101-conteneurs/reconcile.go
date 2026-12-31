// Package orchestration implémente le pattern P101 Conteneurs orchestrés
// du livre The Scaling Edge : on déclare l'état voulu ; une boucle de
// réconciliation compare l'état réel et corrige l'écart, sans fin.
// Code compagnon testé : go test -race ./...
package orchestration

import "fmt"

type Pod struct {
	Name, Node string
	Running    bool
}

type Node struct {
	Name     string
	FreeCPUm int // millicœurs libres
}

// Reconcile renvoie les actions qui ramènent le réel vers le voulu.
func Reconcile(app string, replicas, cpuM int, pods []Pod,
	nodes []Node) []string {
	var acts []string
	alive := 0
	for _, p := range pods {
		if !p.Running {
			acts = append(acts, "supprimer "+p.Name) // ① un mort est remplacé
			continue
		}
		alive++
	}
	for i := alive; i < replicas; i++ { // ② il en manque : on en crée
		placed := false
		for n := range nodes {
			if nodes[n].FreeCPUm >= cpuM { // ③ un nœud qui a la place
				nodes[n].FreeCPUm -= cpuM
				acts = append(acts, fmt.Sprintf("lancer %s-%d sur %s",
					app, len(pods)+i-alive, nodes[n].Name))
				placed = true
				break
			}
		}
		if !placed {
			acts = append(acts, "en attente : aucun nœud libre") // ④
		}
	}
	return acts
}
