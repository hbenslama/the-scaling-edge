// Package shuffle implémente le pattern P080 Partitionnement aléatoire du
// livre The Scaling Edge : chaque client reçoit k serveurs parmi n, tirés
// de façon déterministe ; un client malade ne fait tomber que ses k
// serveurs, et presque aucun autre client ne les partage tous.
// Code compagnon testé : go test -race ./...
package shuffle

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"
)

// Shard rend les k serveurs du client, toujours les mêmes.
func Shard(customer string, n, k int) []int {
	h := fnv.New64a()
	h.Write([]byte(customer))
	r := rand.New(rand.NewPCG(h.Sum64(), 0)) // ① graine tirée du client
	s := r.Perm(n)[:k]                       // ② k serveurs distincts
	slices.Sort(s)
	return s
}

// FullyShared : le client b perd-il tous ses serveurs si a les fait
// tomber ? Seul ce cas rend b indisponible.
func FullyShared(a, b []int) bool {
	for _, x := range b {
		if !slices.Contains(a, x) {
			return false // ③ il reste à b au moins un serveur sain
		}
	}
	return true
}
