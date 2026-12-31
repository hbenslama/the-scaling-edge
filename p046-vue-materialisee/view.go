// Package mview implémente le pattern P046 Vue matérialisée du livre
// The Scaling Edge : le tableau des ventes d'un organisateur est calculé
// à l'avance, mis à jour à chaque vente, et reconstructible à tout moment.
// Code compagnon testé : go test -race ./...
package mview

import "sync"

type Sale struct {
	ID, Organizer string
	Tickets       int
	AmountCts     int64
}

// Row : une ligne prête à afficher, sans calcul à la lecture.
type Row struct {
	Orders    int
	Tickets   int
	AmountCts int64
}

type View struct {
	mu   sync.RWMutex
	rows map[string]Row
	seen map[string]bool // ventes déjà appliquées
}

func New() *View {
	return &View{rows: map[string]Row{}, seen: map[string]bool{}}
}

// Apply met à jour la vue à partir d'une vente, une seule fois.
func (v *View) Apply(s Sale) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.seen[s.ID] {
		return // ① doublon de livraison : ignoré (P030)
	}
	v.seen[s.ID] = true
	r := v.rows[s.Organizer]
	r.Orders++
	r.Tickets += s.Tickets
	r.AmountCts += s.AmountCts // ② incrément, pas recalcul
	v.rows[s.Organizer] = r
}

// Get lit la ligne : une recherche par clé, quel que soit le volume.
func (v *View) Get(org string) Row {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.rows[org]
}

// Rebuild recalcule tout depuis la source de vérité.
func Rebuild(all []Sale) *View {
	v := New()
	for _, s := range all {
		v.Apply(s) // ③ même code qu'en continu : pas de divergence
	}
	return v
}
