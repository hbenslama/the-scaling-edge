package polyglot

import (
	"cmp"
	"maps"
	"slices"
	"testing"
)

// Solution to the exercise of entry P045. Statement and explanation:
// solutions/, at the root of the repository.

// Ranked accepts a document containing at least one word, the most complete first.
func (x *Index) Ranked(q string) []string {
	x.mu.RLock()
	defer x.mu.RUnlock()
	score := map[string]int{}
	seen := map[string]bool{}
	for _, w := range tokens(q) {
		if seen[w] {
			continue // a repeated word counts once
		}
		seen[w] = true
		for _, id := range x.words[w] {
			score[id]++
		}
	}
	ids := slices.Collect(maps.Keys(score))
	slices.SortFunc(ids, func(a, b string) int {
		return cmp.Or(score[b]-score[a], cmp.Compare(a, b)) // on a tie, stable order
	})
	return ids
}

func TestRankedByWordsFound(t *testing.T) {
	x := NewIndex()
	x.Put("e1", "Jazz, Lyon")
	x.Put("e2", "Jazz, Opéra, Lyon")
	x.Put("e3", "Carmen, Opéra")
	x.Put("e4", "Blues, Lille")
	if got := x.Ranked("jazz jazz opera lyon"); !slices.Equal(got, []string{"e2", "e1", "e3"}) {
		t.Fatalf("%v", got)
	}
}
