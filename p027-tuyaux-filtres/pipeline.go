// Package pipeline implémente le pattern P027 Tuyaux et filtres du livre
// The Scaling Edge : chaque étape est un filtre indépendant, relié aux
// autres par un tuyau, avec son propre nombre de travailleurs.
// Code compagnon testé : go test -race ./...
package pipeline

import "sync"

// Stage lance workers copies de fn entre in et le canal renvoyé.
func Stage[In, Out any](in <-chan In, workers int,
	fn func(In) Out) <-chan Out {
	out := make(chan Out, workers) // ① le tuyau entre deux filtres
	var wg sync.WaitGroup
	for range workers { // ② chaque étape a sa propre échelle
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range in {
				out <- fn(v)
			}
		}()
	}
	go func() { // ③ l'étape se ferme quand l'amont est vide
		wg.Wait()
		close(out)
	}()
	return out
}

// Source transforme une liste en tuyau.
func Source[T any](items ...T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for _, it := range items {
			out <- it
		}
	}()
	return out
}
