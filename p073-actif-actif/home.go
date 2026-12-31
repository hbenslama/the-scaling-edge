// Package activeactive implémente le pattern P073 Actif-actif multirégion
// du livre The Scaling Edge : chaque utilisateur a une région d'attache
// où vont ses écritures ; les lectures sont servies sur place ; une région
// perdue est évacuée vers les autres.
// Code compagnon testé : go test -race ./...
package activeactive

import (
	"errors"
	"sync"
)

var ErrNoRegion = errors.New("aucune région disponible")

type Router struct {
	mu      sync.Mutex
	home    map[string]string // utilisateur -> région d'attache
	healthy map[string]bool
}

func New(regions ...string) *Router {
	r := &Router{home: map[string]string{}, healthy: map[string]bool{}}
	for _, g := range regions {
		r.healthy[g] = true
	}
	return r
}

func (r *Router) Attach(user, region string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.home[user] = region
}

// Route : lecture sur place, écriture dans la région d'attache.
func (r *Router) Route(user, local string, write bool) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !write && r.healthy[local] {
		return local, nil // ① lire au plus près, réplique locale
	}
	h := r.home[user]
	if !r.healthy[h] {
		return "", ErrNoRegion // ② jamais d'écriture ailleurs sans évacuer
	}
	return h, nil // ③ un seul écrivain par utilisateur : pas de conflit
}
