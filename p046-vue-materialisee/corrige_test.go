package mview

import "testing"

// Corrigé de l'exercice de la fiche P046. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Refund est un événement à part, avec son propre identifiant.
type Refund struct {
	ID, Organizer string
	Tickets       int
	AmountCts     int64
}

func (v *View) ApplyRefund(r Refund) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.seen[r.ID] { // l'identifiant du remboursement, pas celui de la vente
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
	v.ApplyRefund(second) // deux remboursements partiels de la même vente
	v.Apply(sale)
	if got := v.Get("org-1"); got != (Row{Orders: 1, Tickets: 1, AmountCts: 4_000}) {
		t.Fatalf("%+v", got)
	}
}
