package cqrs

import (
	"maps"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P034. Énoncé et explication :
// corriges/, à la racine du dépôt.

// HourlySales : places vendues par heure, déduites de la baisse des places restantes.
// L'événement de la fiche ne porte pas d'heure : at la fournit (en production, un
// champ OccurredAt écrit par la commande, jamais l'heure de la projection).
type HourlySales struct {
	seen  map[string]Event
	Hours map[string]int
}

func NewHourlySales() *HourlySales {
	return &HourlySales{seen: map[string]Event{}, Hours: map[string]int{}}
}

func (h *HourlySales) Apply(e Event, at time.Time) error {
	prev, known := h.seen[e.Stream]
	switch {
	case e.Version <= prev.Version:
		return nil // ① déjà appliqué
	case e.Version != prev.Version+1:
		return ErrGap // ② même règle que la vue de disponibilité
	}
	if known {
		h.Hours[at.UTC().Format("2006-01-02T15")] += prev.Remaining - e.Remaining
	}
	h.seen[e.Stream] = e
	return nil
}

func TestHourlySalesRebuiltFromTheOutbox(t *testing.T) {
	w := NewWriteModel()
	start := time.Date(2027, 3, 1, 20, 0, 0, 0, time.UTC)
	var at []time.Time
	record := func(offset time.Duration) { at = append(at, start.Add(offset)) }
	w.OpenCategory("show-1/pit", 100)
	record(0)
	for i, qty := range []int{4, 2, 5} { // 20 h 10, 20 h 50, 21 h 30
		if _, err := w.ReserveSeats("show-1/pit", qty); err != nil {
			t.Fatal(err)
		}
		record(time.Duration(10+40*i) * time.Minute)
	}
	play := func(h *HourlySales) {
		for i, e := range w.Outbox(0) {
			if err := h.Apply(e, at[i]); err != nil {
				t.Fatal(err)
			}
		}
	}
	live := NewHourlySales()
	play(live)
	play(live) // tout relivré : rien ne change
	want := map[string]int{"2027-03-01T20": 6, "2027-03-01T21": 5}
	if !maps.Equal(live.Hours, want) {
		t.Fatalf("%v", live.Hours)
	}
	rebuilt := NewHourlySales() // la vue est jetée puis reconstruite de zéro
	play(rebuilt)
	if !maps.Equal(rebuilt.Hours, want) {
		t.Fatalf("reconstruction: %v", rebuilt.Hours)
	}
}
