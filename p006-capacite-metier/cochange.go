// Package cochange implémente le pattern P006 Découpage par capacité
// métier du livre The Scaling Edge : mesurer, dans l'historique Git,
// quels modules changent ensemble. Deux capacités bien découpées changent
// rarement dans le même commit. Code compagnon testé : go test -race ./...
package cochange

import (
	"cmp"
	"slices"
)

// Pair : deux modules et la part des commits où ils changent ensemble.
type Pair struct {
	A, B   string
	Shared int     // commits qui touchent A et B
	Ratio  float64 // Shared / commits qui touchent A ou B
}

// Couplings lit des commits (liste de fichiers modifiés) et renvoie
// les paires dont le ratio atteint min, de la plus couplée à la moins.
func Couplings(commits [][]string, moduleOf func(string) string,
	min float64) []Pair {
	touched := map[string]int{}
	shared := map[[2]string]int{}
	for _, files := range commits {
		set := map[string]bool{}
		for _, f := range files {
			if m := moduleOf(f); m != "" {
				set[m] = true // ① un module compte une fois par commit
			}
		}
		mods := make([]string, 0, len(set))
		for m := range set {
			mods = append(mods, m)
			touched[m]++
		}
		slices.Sort(mods)
		for i := range mods {
			for j := i + 1; j < len(mods); j++ {
				shared[[2]string{mods[i], mods[j]}]++ // ② paire
			}
		}
	}
	var out []Pair
	for k, n := range shared {
		union := touched[k[0]] + touched[k[1]] - n // ③ Jaccard
		r := float64(n) / float64(union)
		if r >= min {
			out = append(out, Pair{k[0], k[1], n, r})
		}
	}
	slices.SortFunc(out, func(x, y Pair) int {
		return cmp.Or(cmp.Compare(y.Ratio, x.Ratio),
			cmp.Compare(x.A+x.B, y.A+y.B))
	})
	return out
}
