// Package level implémente le pattern P024 Lissage de charge par file du
// livre The Scaling Edge : la file absorbe le pic, un consommateur la
// vide au débit que la ressource fragile supporte, et une salle d'attente
// fait la même chose pour des humains. Code compagnon testé : go test -race
package level

import (
	"context"
	"sync"
	"time"
)

// Drain vide in au rythme d'un élément toutes les interval, quelle que
// soit la vitesse d'arrivée : la ressource ne voit jamais le pic.
func Drain(ctx context.Context, in <-chan string, interval time.Duration,
	process func(string)) {
	tick := time.NewTicker(interval) // ① le débit de sortie est fixé
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			select {
			case job, ok := <-in: // ② un élément par battement, au plus
				if !ok {
					return
				}
				process(job)
			default: // file vide : on attend le battement suivant
			}
		}
	}
}

// Room : une salle d'attente numérotée, comme au guichet.
type Room struct {
	mu      sync.Mutex
	next    int // prochain numéro distribué
	serving int // les numéros <= serving peuvent entrer
}

// Join donne un numéro ; il ne change plus, même si le client recharge.
func (r *Room) Join() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	return r.next
}

// Advance fait entrer n personnes de plus, selon la capacité mesurée.
func (r *Room) Advance(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.serving = min(r.serving+n, r.next) // ③ jamais plus que la file
}

// Ahead renvoie le nombre de personnes devant ; 0 : c'est votre tour.
func (r *Room) Ahead(ticket int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return max(0, ticket-r.serving)
}
