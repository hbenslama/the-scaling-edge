// Package iac implémente le pattern P106 Infrastructure décrite en code
// du livre The Scaling Edge : on compare l'état voulu, versionné dans
// le dépôt, à l'état réel, et on en tire un plan relu avant application.
// Code compagnon testé : go test -race ./...
package iac

import (
	"fmt"
	"sort"
)

// Resource : une ressource et ses attributs, par exemple taille=medium.
type Resource map[string]string

// Plan liste les changements, dans un ordre stable pour la relecture.
func Plan(want, have map[string]Resource) []string {
	var plan []string
	for _, name := range keys(want) {
		cur, ok := have[name]
		if !ok { // ① absente : à créer
			plan = append(plan, "+ créer "+name)
			continue
		}
		for _, k := range keys2(want[name]) { // ② écart d'attribut
			if cur[k] != want[name][k] {
				plan = append(plan, fmt.Sprintf(
					"~ modifier %s %s : %s, puis %s",
					name, k, cur[k], want[name][k]))
			}
		}
	}
	for _, name := range keys(have) {
		if _, ok := want[name]; !ok { // ③ hors du code : à supprimer
			plan = append(plan, "- supprimer "+name)
		}
	}
	return plan
}

func keys(m map[string]Resource) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func keys2(m Resource) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
