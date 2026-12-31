// Package gitops implémente le pattern P110 GitOps du livre
// The Scaling Edge : un agent dans le cluster tire l'état voulu du
// dépôt Git et ramène sans cesse la production vers lui.
// Code compagnon testé : go test -race ./...
package gitops

import (
	"fmt"
	"sort"
)

// Agent tourne dans le cluster ; personne ne pousse vers la
// production.
type Agent struct {
	Synced string // dernier commit appliqué
}

// Reconcile aligne live sur l'état voulu du commit rev et renvoie les
// actions menées.
func (a *Agent) Reconcile(rev string, want, live map[string]string) []string {
	var acts []string
	names := make([]string, 0, len(want))
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if live[n] != want[n] { // ① écart, quelle qu'en soit l'origine
			acts = append(acts, fmt.Sprintf("appliquer %s %s (trouvé : %s)",
				n, want[n], orNone(live[n])))
			live[n] = want[n]
		}
	}
	for n := range live {
		if _, ok := want[n]; !ok { // ② absent du dépôt : élagué
			acts = append(acts, "élaguer "+n)
			delete(live, n)
		}
	}
	a.Synced = rev // ③ la production correspond à ce commit
	return acts
}

func orNone(s string) string {
	if s == "" {
		return "absent"
	}
	return s
}
