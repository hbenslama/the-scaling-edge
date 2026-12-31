// Package replication implémente le pattern P077 Réplication interrégion
// du livre The Scaling Edge : la réplique applique le journal du primaire
// avec un retard qu'on mesure, et qui devient la perte en cas de bascule.
// Code compagnon testé : go test -race ./...
package replication

import "sync"

type Pair struct {
	mu      sync.Mutex
	written int64 // dernière position écrite sur le primaire (Paris)
	applied int64 // dernière position appliquée sur la réplique
	MaxLag  int64 // seuil d'alerte, en écritures
}

func (p *Pair) Write() {
	p.mu.Lock()
	p.written++
	p.mu.Unlock()
}

// Ship applique jusqu'à n écritures en attente (réplication asynchrone).
func (p *Pair) Ship(n int64) {
	p.mu.Lock()
	p.applied = min(p.written, p.applied+n) // ① la réplique suit, en retard
	p.mu.Unlock()
}

// Lag est le RPO réel à cet instant : ce qu'une bascule perdrait.
func (p *Pair) Lag() (lag int64, alert bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	lag = p.written - p.applied
	return lag, lag > p.MaxLag // ② alerter avant la panne, pas après
}

// Failover promeut la réplique ; les écritures non répliquées sont
// mises de côté pour être réconciliées, jamais écrasées.
func (p *Pair) Failover() (lost int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	lost = p.written - p.applied // ③ à rejouer ou à traiter à la main
	p.written = p.applied
	return lost
}
