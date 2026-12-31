// Package routage implémente le pattern P125 Routage et repli de
// modèles du livre The Scaling Edge : chaque tâche va au modèle le moins
// cher qui sait la faire, avec une chaîne de repli quand il manque.
// Code compagnon testé : go test -race ./...
package routage

import (
	"context"
	"fmt"
)

// Model : un modèle, son prix et son appel.
type Model struct {
	Name         string
	EurosPerMTok float64 // prix par million de jetons
	Call         func(ctx context.Context, prompt string) (string, int, error)
}

// Route : une sorte de tâche et sa chaîne de modèles, du préféré au
// dernier recours.
type Route struct {
	Kind  string
	Chain []Model
}

// Router choisit la chaîne selon la sorte de tâche.
type Router struct {
	Routes  map[string]Route
	Default Route
}

// Do exécute la tâche et rend le modèle utilisé et le coût.
func (r Router) Do(ctx context.Context, kind, prompt string) (
	out, used string, cost float64, err error) {
	route, ok := r.Routes[kind] // ① la tâche choisit la chaîne
	if !ok {
		route = r.Default
	}
	var last error
	for _, m := range route.Chain {
		if err := ctx.Err(); err != nil {
			return "", "", 0, err
		}
		res, tok, err := m.Call(ctx, prompt)
		if err != nil { // ② repli sur le suivant
			last = fmt.Errorf("%s : %w", m.Name, err)
			continue
		}
		cost := float64(tok) / 1e6 * m.EurosPerMTok // ③ coût réel
		return res, m.Name, cost, nil
	}
	return "", "", 0, fmt.Errorf("chaîne %s épuisée : %w",
		route.Kind, last)
}
