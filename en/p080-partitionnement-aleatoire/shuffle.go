// Package shuffle implements the P080 Shuffle Sharding pattern from the
// book The Scaling Edge: each client gets k servers out of n, drawn
// deterministically; a sick client only takes down its own k servers, and
// almost no other client shares all of them.
// Tested companion code: go test -race ./...
package shuffle

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"
)

// Shard returns the client's k servers, always the same ones.
func Shard(customer string, n, k int) []int {
	h := fnv.New64a()
	h.Write([]byte(customer))
	r := rand.New(rand.NewPCG(h.Sum64(), 0)) // ① seed from the client
	s := r.Perm(n)[:k]                       // ② k distinct servers
	slices.Sort(s)
	return s
}

// FullyShared: does client b lose all its servers if a brings them
// down? Only that case makes b unavailable.
func FullyShared(a, b []int) bool {
	for _, x := range b {
		if !slices.Contains(a, x) {
			return false // ③ b still has at least one healthy server
		}
	}
	return true
}
