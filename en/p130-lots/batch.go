// Package batches implements the P130 Asynchronous Batch Inference pattern
// from the book The Scaling Edge: massive, non-urgent processing goes out
// in batches, outside the real-time quotas, and only the failed items are
// retried.
// Tested companion code: go test -race ./...
package batches

import "fmt"

// Item: an item to process, identified so that it can be retried without duplicates.
type Item struct{ ID, Input string }

// Split cuts into batches of at most size items.
func Split(items []Item, size int) [][]Item {
	var out [][]Item
	for i := 0; i < len(items); i += size {
		out = append(out, items[i:min(i+size, len(items))])
	}
	return out
}

// Submit sends a batch and returns, later, the results and the failures.
type Submit func(batch []Item) (done map[string]string, failed []Item)

// Process handles everything, retrying failures at most retries times.
func Process(items []Item, size, retries int, submit Submit,
	log func(string)) (map[string]string, []Item) {
	results := map[string]string{}
	todo := items
	for round := 0; round <= retries && len(todo) > 0; round++ {
		var failed []Item
		for i, b := range Split(todo, size) { // ① bounded batches
			done, f := submit(b)
			for id, out := range done {
				results[id] = out // ② by identifier: no duplicates
			}
			failed = append(failed, f...)
			log(fmt.Sprintf("pass %d, batch %d: %d done, %d failed",
				round+1, i+1, len(done), len(f)))
		}
		todo = failed // ③ only failures are retried
	}
	return results, todo
}
