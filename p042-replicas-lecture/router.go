// Package replicas implémente le pattern P042 Réplicas en lecture du
// livre The Scaling Edge : les lectures vont aux réplicas, sauf quand le
// retard de réplication ferait lire une donnée périmée à son auteur.
// Code compagnon testé : go test -race ./...
package replicas

import (
	"sync/atomic"
	"time"
)

// Router choisit entre la base principale et ses réplicas.
type Router struct {
	Primary  string
	Replicas []string
	Lag      func() time.Duration // retard maximal mesuré des réplicas
	MaxLag   time.Duration        // au-delà, les réplicas sont écartés
	next     atomic.Uint64
}

// Read renvoie la base à lire. lastWrite est la date de la dernière
// écriture de l'utilisateur (zéro s'il n'a rien écrit récemment).
func (r *Router) Read(lastWrite, now time.Time) string {
	lag := r.Lag()
	if len(r.Replicas) == 0 || lag > r.MaxLag {
		return r.Primary // ① réplicas trop en retard : principale
	}
	if !lastWrite.IsZero() && now.Sub(lastWrite) <= lag {
		return r.Primary // ② sa propre écriture n'est pas encore copiée
	}
	i := r.next.Add(1) % uint64(len(r.Replicas)) // ③ tourniquet
	return r.Replicas[i]
}

// Write va toujours à la base principale.
func (r *Router) Write() string { return r.Primary }
