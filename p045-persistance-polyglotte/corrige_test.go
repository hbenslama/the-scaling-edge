package polyglot

import (
	"cmp"
	"maps"
	"slices"
	"testing"
)

// Corrigé de l'exercice de la fiche P045. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Ranked accepte un document qui contient au moins un mot, les plus complets d'abord.
func (x *Index) Ranked(q string) []string {
	x.mu.RLock()
	defer x.mu.RUnlock()
	score := map[string]int{}
	seen := map[string]bool{}
	for _, w := range tokens(q) {
		if seen[w] {
			continue // un mot répété ne compte qu'une fois
		}
		seen[w] = true
		for _, id := range x.words[w] {
			score[id]++
		}
	}
	ids := slices.Collect(maps.Keys(score))
	slices.SortFunc(ids, func(a, b string) int {
		return cmp.Or(score[b]-score[a], cmp.Compare(a, b)) // à égalité, ordre stable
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
