package indextable

import (
	"slices"
	"testing"
)

// Solution to the exercise of entry P047. Statement and explanation:
// solutions/, at the root of the repository.

// Rename moves the orders of one email to another, in one go.
func (x *Index) Rename(from, to string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	a, b := norm(from), norm(to)
	if a == b {
		return // only the case changes
	}
	for _, l := range x.byEm[a] {
		if !slices.Contains(x.byEm[b], l) {
			x.byEm[b] = append(x.byEm[b], l)
		}
	}
	delete(x.byEm, a)
}

func TestRenameMovesEveryOrder(t *testing.T) {
	x := New()
	x.Add("old@mail.fr", Location{12, "ord-1"})
	x.Add("old@mail.fr", Location{305, "ord-2"})
	x.Add("new@mail.fr", Location{12, "ord-3"})
	x.Rename("old@mail.fr", "New@mail.fr")
	x.Rename("old@mail.fr", "New@mail.fr") // replayed with no effect
	x.Rename("new@mail.fr", "NEW@mail.fr")
	if len(x.Lookup("old@mail.fr")) != 0 || len(x.Lookup("new@mail.fr")) != 3 {
		t.Fatalf("%v", x.Lookup("new@mail.fr"))
	}
}
