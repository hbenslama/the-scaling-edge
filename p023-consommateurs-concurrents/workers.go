// Package workers implémente le pattern P023 Consommateurs concurrents du
// livre The Scaling Edge : plusieurs consommateurs vident la même file,
// et la loi de Little dit combien il en faut.
// Code compagnon testé : go test -race ./...
package workers

import (
	"context"
	"math"
	"sync"
	"time"
)

// Needed : consommateurs nécessaires pour suivre un débit d'arrivée,
// avec une marge (0,7 = chaque consommateur occupé 70 % du temps).
func Needed(perSecond float64, service time.Duration, target float64) int {
	busy := perSecond * service.Seconds() // ① loi de Little : L = λ × W
	return int(math.Ceil(busy / target))
}

// Run lance n consommateurs qui se partagent les messages de next.
// next renvoie false quand la file est vide pour de bon.
func Run(ctx context.Context, n int, next func() (string, bool),
	handle func(context.Context, string) error,
	ack func(string)) {
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				id, ok := next() // ② chacun prend le suivant disponible
				if !ok {
					return
				}
				if handle(ctx, id) == nil {
					ack(id) // ③ sinon, la file le relivrera
				}
			}
		}()
	}
	wg.Wait()
}
