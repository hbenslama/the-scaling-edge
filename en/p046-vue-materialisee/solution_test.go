package mview

import "testing"

// Solution to the exercise of entry P046. Statement and explanation:
// solutions/, at the root of the repository.

// Refund is an event of its own, with its own ID.
type Refund struct {
	ID, Organizer string
	Tickets       int
	AmountCts     int64
}

func (v *View) ApplyRefund(r Refund) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.seen[r.ID] { // the refund's ID, not the sale's
		return
	}
	v.seen[r.ID] = true
	row := v.rows[r.Organizer]
	row.Tickets -= r.Tickets
	row.AmountCts -= r.AmountCts
	v.rows[r.Organizer] = row
}

func TestReplayedRefundCountsOnce(t *testing.T) {
	v := New()
	sale := Sale{ID: "ord-1", Organizer: "org-1", Tickets: 3, AmountCts: 12_000}
	first := Refund{ID: "refund-1", Organizer: "org-1", Tickets: 1, AmountCts: 4_000}
	second := Refund{ID: "refund-2", Organizer: "org-1", Tickets: 1, AmountCts: 4_000}
	v.Apply(sale)
	for range 3 {
		v.ApplyRefund(first)
	}
	v.ApplyRefund(second) // two partial refunds of the same sale
	v.Apply(sale)
	if got := v.Get("org-1"); got != (Row{Orders: 1, Tickets: 1, AmountCts: 4_000}) {
		t.Fatalf("%+v", got)
	}
}
