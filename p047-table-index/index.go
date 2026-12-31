// Package indextable implémente le pattern P047 Table d'index du livre
// The Scaling Edge : les billets sont partitionnés par organisateur ; une
// table d'index dit, pour un e-mail d'acheteur, où sont ses commandes.
// Code compagnon testé : go test -race ./...
package indextable

import (
	"strings"
	"sync"
)

// Location : où trouver une commande dans les partitions (P043).
type Location struct {
	Shard int
	Order string
}

// Index : clé secondaire -> emplacements, partitionnée par cette clé.
type Index struct {
	mu   sync.RWMutex
	byEm map[string][]Location
}

func New() *Index { return &Index{byEm: map[string][]Location{}} }

func norm(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Add est appelé à chaque commande, après l'écriture dans sa partition
// (ou par un abonné à order.placed, cohérence à terme).
func (x *Index) Add(email string, loc Location) {
	x.mu.Lock()
	defer x.mu.Unlock()
	k := norm(email) // ① une seule forme de la clé
	for _, l := range x.byEm[k] {
		if l == loc {
			return // ② idempotent : un doublon ne crée rien
		}
	}
	x.byEm[k] = append(x.byEm[k], loc)
}

// Lookup renvoie les emplacements : seules ces partitions seront lues.
func (x *Index) Lookup(email string) []Location {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return append([]Location(nil), x.byEm[norm(email)]...) // ③
}

// Shards déduit l'ensemble des partitions à interroger.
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
