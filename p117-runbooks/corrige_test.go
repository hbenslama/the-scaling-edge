package runbooks

import (
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P117. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Daily limite le nombre de gestes par jour, toutes causes confondues.
type Daily struct {
	Max  int
	day  string
	used int
}

func (d *Daily) Run(rb *Runbook, now time.Time) string {
	if day := now.Format(time.DateOnly); day != d.day {
		d.day, d.used = day, 0
	}
	if d.used >= d.Max {
		return rb.Name + ": limite du jour atteinte, escalade"
	}
	before := rb.last
	out := rb.Run(now)
	if rb.last != before { // un geste a vraiment été tenté
		d.used++
	}
	return out
}

func TestThreeActionsPerDay(t *testing.T) {
	fixes, sick := 0, true
	rb := &Runbook{Name: "pool", Cooldown: time.Minute,
		Diagnose: func() (bool, string) { return sick, "pool" }, Fix: func() error { fixes++; return nil }}
	d := &Daily{Max: 3}
	now := time.Date(2027, 3, 1, 8, 0, 0, 0, time.UTC)
	sick = false
	d.Run(rb, now) // diagnostic négatif : ne consomme rien
	sick = true
	for range 5 {
		now = now.Add(time.Hour)
		d.Run(rb, now)
	}
	if fixes != 3 {
		t.Fatal(fixes)
	}
	d.Run(rb, now.AddDate(0, 0, 1))
	if fixes != 4 {
		t.Fatal(fixes)
	}
}
