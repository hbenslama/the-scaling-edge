// Package aggregate implémente le pattern P014 Agrégation par passerelle
// du livre The Scaling Edge : un appel client, plusieurs appels internes
// en parallèle, une réponse unique, partielle si un élément facultatif
// manque. Code compagnon testé : go test -race ./...
package aggregate

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Part : un appel interne et son caractère obligatoire ou non.
type Part struct {
	Fetch    func(ctx context.Context) (any, error)
	Required bool
}

// Result : les données obtenues et la liste de ce qui manque.
type Result struct {
	Data    map[string]any `json:"data"`
	Missing []string       `json:"missing,omitempty"`
}

// Aggregate lance toutes les parties en parallèle sous un délai commun.
func Aggregate(ctx context.Context, budget time.Duration,
	parts map[string]Part) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, budget) // ① un budget global
	defer cancel()
	type out struct {
		name string
		v    any
		err  error
	}
	ch := make(chan out, len(parts))
	var wg sync.WaitGroup
	for name, p := range parts {
		wg.Add(1)
		go func() { // ② tout part en même temps
			defer wg.Done()
			v, err := p.Fetch(ctx)
			ch <- out{name, v, err}
		}()
	}
	wg.Wait()
	close(ch)
	res := Result{Data: map[string]any{}}
	for o := range ch {
		if o.err == nil {
			res.Data[o.name] = o.v
			continue
		}
		if parts[o.name].Required { // ③ l'essentiel manque : échec
			return Result{}, fmt.Errorf("aggregate: %s: %w", o.name, o.err)
		}
		res.Missing = append(res.Missing, o.name) // ④ réponse partielle
	}
	return res, nil
}
