// Package routing implémente le pattern P094 Routage selon le tenant du
// livre The Scaling Edge : chaque requête est rattachée à son client,
// puis envoyée à la cellule, la région ou la pile qui le sert.
// Code compagnon testé : go test -race ./...
package routing

import (
	"errors"
	"strings"
	"sync"
)

var ErrUnknown = errors.New("client inconnu")

type Placement struct {
	Tenant, Region, Target string
}

// Directory : l'annuaire des placements, mis en cache par chaque routeur.
type Directory struct {
	mu sync.RWMutex
	m  map[string]Placement
}

func (d *Directory) Set(p Placement) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.m == nil {
		d.m = map[string]Placement{}
	}
	d.m[p.Tenant] = p
}

// Resolve tire le client du sous-domaine, puis cherche son placement.
func (d *Directory) Resolve(host string) (Placement, error) {
	tenant, _, ok := strings.Cut(host, ".") // ① lyon.scena.app : lyon
	if !ok || tenant == "" {
		return Placement{}, ErrUnknown
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	p, ok := d.m[tenant]
	if !ok {
		return Placement{}, ErrUnknown // ② jamais de cible par défaut
	}
	return p, nil // ③ déplacer un client : changer une ligne ici
}
