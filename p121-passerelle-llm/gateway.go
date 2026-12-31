// Package passerelle implémente le pattern P121 Passerelle LLM du livre
// The Scaling Edge : un point d'entrée unique vers les fournisseurs de
// modèles, qui détient les clés, applique les quotas par équipe,
// journalise et bascule vers un autre fournisseur en cas d'échec.
// Code compagnon testé : go test -race ./...
package passerelle

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Provider : un fournisseur de modèle, derrière une interface commune.
type Provider interface {
	Name() string
	Complete(ctx context.Context, prompt string) (string, int, error)
}

// ErrQuota : l'équipe a consommé son budget de jetons.
var ErrQuota = errors.New("quota de jetons atteint")

// Gateway : les clés et les quotas vivent ici, pas dans les équipes.
type Gateway struct {
	Providers []Provider     // par ordre de préférence
	Quota     map[string]int // jetons par équipe et par période
	Log       func(string)
	mu        sync.Mutex
	used      map[string]int
}

// Complete sert une demande pour le compte d'une équipe.
func (g *Gateway) Complete(ctx context.Context, team, prompt string) (
	string, error) {
	g.mu.Lock()
	if g.used == nil {
		g.used = map[string]int{}
	}
	if g.used[team] >= g.Quota[team] { // ① quota par équipe
		g.mu.Unlock()
		g.Log(fmt.Sprintf("équipe=%s refus=quota", team))
		return "", ErrQuota
	}
	g.mu.Unlock()
	var last error
	for _, p := range g.Providers { // ② repli dans l'ordre
		out, tokens, err := p.Complete(ctx, prompt)
		if err != nil {
			g.Log(fmt.Sprintf("équipe=%s fournisseur=%s erreur=%v",
				team, p.Name(), err))
			last = err
			continue
		}
		g.mu.Lock()
		g.used[team] += tokens // ③ la consommation est comptée ici
		g.mu.Unlock()
		g.Log(fmt.Sprintf("équipe=%s fournisseur=%s jetons=%d",
			team, p.Name(), tokens))
		return out, nil
	}
	return "", fmt.Errorf("tous les fournisseurs ont échoué : %w", last)
}
