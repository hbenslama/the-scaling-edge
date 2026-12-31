// Package alertes implémente le pattern P115 Alertes sur symptômes du
// livre The Scaling Edge : on n'appelle l'astreinte que pour ce que le
// client subit ; les causes vont dans des tickets et des tableaux.
// Code compagnon testé : go test -race ./...
package alertes

import (
	"fmt"
	"sort"
)

// Alert : une alerte levée par la supervision.
type Alert struct {
	Name, Service string
	Symptom       bool // le client le subit-il ?
}

// Route décide qui est dérangé, et comment.
func Route(alerts []Alert) (pages []string, tickets int) {
	bySvc := map[string][]string{}
	for _, a := range alerts {
		if !a.Symptom { // ① une cause seule n'appelle personne
			tickets++
			continue
		}
		bySvc[a.Service] = append(bySvc[a.Service], a.Name)
	}
	svcs := make([]string, 0, len(bySvc))
	for s := range bySvc {
		svcs = append(svcs, s)
	}
	sort.Strings(svcs)
	for _, s := range svcs { // ② un appel par parcours, pas par alerte
		pages = append(pages, fmt.Sprintf("appel : %s (%d signaux)",
			s, len(bySvc[s])))
	}
	return pages, tickets
}
