// Package cell implémente le pattern P009 Architecture cellulaire du livre
// The Scaling Edge : un routeur de cellules, la couche la plus mince
// possible, qui place chaque organisateur dans une cellule et l'y garde.
// Code compagnon testé : go test -race ./...
package cell

import (
	"errors"
	"sync"
)

// Cell : une copie complète de la pile, de taille maximale fixe.
type Cell struct {
	ID      string
	Max     int  // organisateurs au plus : la cellule ne grossit pas
	Healthy bool // une cellule malade ne reçoit plus de nouveaux venus
}

var ErrNoCapacity = errors.New("cell: aucune cellule disponible")

// Router tient la table de placement organisateur -> cellule.
type Router struct {
	mu        sync.Mutex
	cells     map[string]*Cell
	placement map[string]string
	load      map[string]int
}

func NewRouter(cells ...Cell) *Router {
	r := &Router{cells: map[string]*Cell{},
		placement: map[string]string{}, load: map[string]int{}}
	for _, c := range cells {
		r.cells[c.ID] = &c
	}
	return r
}

// Route renvoie la cellule d'un organisateur et le place s'il est nouveau.
func (r *Router) Route(tenant string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id, ok := r.placement[tenant]; ok {
		return id, nil // ① toujours la même cellule, saine ou non
	}
	best, bestFree := "", 0
	for id, c := range r.cells { // ② la plus libre, saine, non pleine
		free := c.Max - r.load[id]
		if !c.Healthy || free <= 0 {
			continue
		}
		if free > bestFree || free == bestFree && id < best {
			best, bestFree = id, free
		}
	}
	if best == "" {
		return "", ErrNoCapacity // ③ il est temps d'ajouter une cellule
	}
	r.placement[tenant] = best
	r.load[best]++
	return best, nil
}

// SetHealthy marque une cellule ; ses organisateurs ne sont pas déplacés.
func (r *Router) SetHealthy(id string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c := r.cells[id]; c != nil {
		c.Healthy = ok
	}
}

// Move déplace un organisateur, une fois ses données copiées.
func (r *Router) Move(tenant, to string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	from, ok := r.placement[tenant]
	c := r.cells[to]
	if !ok || c == nil || r.load[to] >= c.Max {
		return ErrNoCapacity
	}
	r.load[from]--
	r.load[to]++
	r.placement[tenant] = to
	return nil
}
