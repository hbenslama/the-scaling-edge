// Package pipeline implements the P027 Pipes and Filters pattern from the
// book The Scaling Edge: each step is an independent filter, connected to
// the others by a pipe, with its own number of workers.
// Tested companion code: go test -race ./...
package pipeline

import "sync"

// Stage runs workers copies of fn between in and the returned channel.
func Stage[In, Out any](in <-chan In, workers int,
	fn func(In) Out) <-chan Out {
	out := make(chan Out, workers) // ① the pipe between two filters
	var wg sync.WaitGroup
	for range workers { // ② each stage has its own scale
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range in {
				out <- fn(v)
			}
		}()
	}
	go func() { // ③ the stage closes when upstream is empty
		wg.Wait()
		close(out)
	}()
	return out
}

// Source turns a list into a pipe.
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
