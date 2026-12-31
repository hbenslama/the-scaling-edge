// Package fallback implémente le pattern P065 Repli et dégradation
// maîtrisée du livre The Scaling Edge : si les recommandations ne
// répondent pas, l'écran affiche la dernière version connue, puis une
// sélection fixe, mais il s'affiche.
// Code compagnon testé : go test -race ./...
package fallback

import (
	"context"
	"sync"
)

type Source string

const (
	Live   Source = "service"
	Stale  Source = "dernière version connue"
	Static Source = "sélection par défaut"
)

type Recos struct {
	mu      sync.Mutex
	last    map[string][]string
	fetch   func(ctx context.Context, user string) ([]string, error)
	Default []string
}

func New(fetch func(context.Context, string) ([]string, error),
	def []string) *Recos {
	return &Recos{last: map[string][]string{}, fetch: fetch, Default: def}
}

// For renvoie toujours une liste, et dit d'où elle vient.
func (r *Recos) For(ctx context.Context, user string) ([]string, Source) {
	if v, err := r.fetch(ctx, user); err == nil {
		r.mu.Lock()
		r.last[user] = v // ① garder de quoi se replier plus tard
		r.mu.Unlock()
		return v, Live
	}
	r.mu.Lock()
	v, ok := r.last[user]
	r.mu.Unlock()
	if ok {
		return v, Stale // ② moins frais, mais personnel
	}
	return r.Default, Static // ③ générique, mais l'écran s'affiche
}
