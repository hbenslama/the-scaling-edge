// Package conformite implémente le pattern P120 Décisions
// d'architecture et fonctions de conformité du livre The Scaling Edge :
// une décision écrite dans un ADR devient un test qui échoue dès que le
// code s'en écarte.
// Code compagnon testé : go test -race ./...
package conformite

import (
	"fmt"
	"sort"
	"strings"
)

// Rule : un paquet qui ne doit pas dépendre d'un autre, et l'ADR qui
// l'a décidé.
type Rule struct {
	From, To, ADR string
}

// Check renvoie les violations, triées, avec l'ADR à relire.
func Check(imports map[string][]string, rules []Rule) []string {
	var out []string
	for pkg, deps := range imports {
		for _, d := range deps {
			for _, r := range rules {
				if strings.HasPrefix(pkg, r.From) &&
					strings.HasPrefix(d, r.To) { // ① dépendance interdite
					out = append(out, fmt.Sprintf("%s importe %s (%s)",
						pkg, d, r.ADR))
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// Cycle cherche une dépendance circulaire entre paquets.
func Cycle(imports map[string][]string) []string {
	state := map[string]int{} // 0 inconnu, 1 en cours, 2 fini
	var path []string
	var visit func(string) []string
	visit = func(p string) []string {
		if state[p] == 1 { // ② on revient sur un paquet en cours
			i := indexOf(path, p)
			return append(append([]string{}, path[i:]...), p)
		}
		if state[p] == 2 {
			return nil
		}
		state[p] = 1
		path = append(path, p)
		for _, d := range imports[p] {
			if c := visit(d); c != nil {
				return c
			}
		}
		path = path[:len(path)-1]
		state[p] = 2
		return nil
	}
	keys := make([]string, 0, len(imports))
	for k := range imports {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if c := visit(k); c != nil {
			return c
		}
	}
	return nil
}

func indexOf(s []string, v string) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}
