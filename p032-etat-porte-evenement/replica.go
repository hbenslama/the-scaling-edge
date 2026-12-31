// Package replica implémente le pattern P032 État porté par l'événement
// du livre The Scaling Edge : chaque événement transporte l'état complet
// et sa version ; l'abonné tient sa propre copie locale.
// Code compagnon testé : go test -race ./...
package replica

import (
	"errors"
	"sync"
)

// EventChanged : l'état du concert après le changement, versionné.
type EventChanged struct {
	EventID  string
	Title    string
	StartsAt string
	Capacity int
	Version  int
	Deleted  bool
}

// Replica : la copie locale de la billetterie, lue sans appel réseau.
type Replica struct {
	mu   sync.RWMutex
	data map[string]EventChanged
}

func New() *Replica { return &Replica{data: map[string]EventChanged{}} }

// Apply garde la version la plus récente, quel que soit l'ordre reçu.
func (r *Replica) Apply(e EventChanged) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.data[e.EventID]
	if ok && cur.Version >= e.Version {
		return false // ① plus ancien ou doublon : ignoré
	}
	r.data[e.EventID] = e // ② remplace, sans relire le producteur
	return true
}

var ErrUnknown = errors.New("replica: concert inconnu")

// Get lit la copie locale ; le catalogue peut être arrêté.
func (r *Replica) Get(id string) (EventChanged, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.data[id]
	if !ok || e.Deleted { // ③ suppression transmise comme un état
		return EventChanged{}, ErrUnknown
	}
	return e, nil
}
