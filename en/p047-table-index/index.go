// Package indextable implements the P047 Index Table pattern from the book
// The Scaling Edge: tickets are partitioned by organizer; an index table
// tells, for a buyer's email, where their orders are.
// Tested companion code: go test -race ./...
package indextable

import (
	"strings"
	"sync"
)

// Location: where to find an order in the partitions (P043).
type Location struct {
	Shard int
	Order string
}

// Index: secondary key -> locations, partitioned by that key.
type Index struct {
	mu   sync.RWMutex
	byEm map[string][]Location
}

func New() *Index { return &Index{byEm: map[string][]Location{}} }

func norm(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Add is called on every order, after the write to its shard
// (or by an order.placed subscriber, eventually consistent).
func (x *Index) Add(email string, loc Location) {
	x.mu.Lock()
	defer x.mu.Unlock()
	k := norm(email) // ① a single form of the key
	for _, l := range x.byEm[k] {
		if l == loc {
			return // ② idempotent: a duplicate creates nothing
		}
	}
	x.byEm[k] = append(x.byEm[k], loc)
}

// Lookup returns the locations: only these shards will be read.
func (x *Index) Lookup(email string) []Location {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return append([]Location(nil), x.byEm[norm(email)]...) // ③
}

// Shards derives the set of partitions to query.
func Shards(locs []Location) []int {
	seen := map[int]bool{}
	var out []int
	for _, l := range locs {
		if !seen[l.Shard] {
			seen[l.Shard] = true
			out = append(out, l.Shard)
		}
	}
	return out
}
