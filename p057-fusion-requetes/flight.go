// Package flight implémente le pattern P057 Fusion des requêtes du livre
// The Scaling Edge : quand mille lecteurs demandent la même clé absente,
// un seul charge la base, les autres attendent son résultat.
// Code compagnon testé : go test -race ./...
package flight

import "sync"

type call struct {
	wg   sync.WaitGroup
	val  string
	err  error
	dups int
}

type Group struct {
	mu sync.Mutex
	m  map[string]*call
}

// Do exécute fn une seule fois par clé à un instant donné.
func (g *Group) Do(key string, fn func() (string, error)) (string, error) {
	g.mu.Lock()
	if g.m == nil {
		g.m = map[string]*call{}
	}
	if c, ok := g.m[key]; ok {
		c.dups++
		g.mu.Unlock()
		c.wg.Wait() // ① un chargement est en cours : on l'attend
		return c.val, c.err
	}
	c := &call{}
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock()

	c.val, c.err = fn() // ② le seul appel à la base
	c.wg.Done()

	g.mu.Lock()
	delete(g.m, key) // ③ l'appel suivant rechargera, rien n'est gardé
	g.mu.Unlock()
	return c.val, c.err
}

// Waiting dit combien d'appelants attendent la clé (mesure, tests).
func (g *Group) Waiting(key string) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	if c, ok := g.m[key]; ok {
		return c.dups
	}
	return 0
}
