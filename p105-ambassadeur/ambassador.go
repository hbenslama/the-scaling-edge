// Package ambassadeur implémente le pattern P105 Ambassadeur du livre
// The Scaling Edge : un proxy local porte la connexion au service
// distant (points d'accès, délais, nouvelles tentatives), et le code
// métier appelle simplement localhost.
// Code compagnon testé : go test -race ./...
package ambassadeur

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

// Ambassador parle au service distant à la place de l'application.
type Ambassador struct {
	Endpoints []string      // répliques du service distant
	Tries     int           // tentatives au total
	PerTry    time.Duration // délai de chaque tentative
	Client    *http.Client
	Log       func(string)
	next      atomic.Int64
}

// Get envoie une requête idempotente, en changeant de réplique à
// chaque échec.
func (a *Ambassador) Get(ctx context.Context, path string) (int, error) {
	var last error
	for try := 1; try <= a.Tries; try++ {
		n := a.next.Add(1) - 1
		base := a.Endpoints[int(n)%len(a.Endpoints)]       // ① tourniquet
		tctx, cancel := context.WithTimeout(ctx, a.PerTry) // ②
		req, _ := http.NewRequestWithContext(tctx, "GET", base+path, nil)
		resp, err := a.Client.Do(req)
		cancel()
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 500 { // ③ 4xx : inutile de réessayer
				return resp.StatusCode, nil
			}
			err = fmt.Errorf("statut %d", resp.StatusCode)
		}
		a.Log(fmt.Sprintf("tentative %d : %v", try, err))
		last = err
		backoff := time.Duration(try*try) * 10 * time.Millisecond
		select { // ④ attente croissante
		case <-time.After(backoff):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	return 0, fmt.Errorf("abandon après %d tentatives : %w", a.Tries, last)
}
