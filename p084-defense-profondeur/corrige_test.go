package depth

import (
	"slices"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P084. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Watch observe sans bloquer : elle compte les actions d'un compte sur une minute.
type Watch struct {
	Max   int
	Now   func() time.Time
	Alert func(actor string, n int)
	seen  map[string][]time.Time
}

func (w *Watch) See(actor string) {
	now := w.Now()
	recent := slices.DeleteFunc(w.seen[actor], func(t time.Time) bool { return now.Sub(t) >= time.Minute })
	w.seen[actor] = append(recent, now)
	if n := len(w.seen[actor]); n == w.Max+1 {
		w.Alert(actor, n) // une alerte au franchissement, pas une par action
	}
}

func TestDetectionAlertsWithoutBlocking(t *testing.T) {
	now := time.Unix(0, 0)
	var alerts []string
	w := &Watch{Max: 100, Now: func() time.Time { return now }, seen: map[string][]time.Time{},
		Alert: func(a string, n int) { alerts = append(alerts, a) }}
	r := Request{TokenValid: true, Role: "support", Action: "read", Rows: 1}
	for range 150 { // chaque lecture, prise seule, est permise
		if by, blocked := Evaluate(Scena(), r); blocked {
			t.Fatal(by)
		}
		w.See("agent-17")
		now = now.Add(200 * time.Millisecond)
	}
	for range 150 { // au rythme normal, rien
		w.See("agent-3")
		now = now.Add(2 * time.Second)
	}
	if !slices.Equal(alerts, []string{"agent-17"}) {
		t.Fatalf("%v", alerts)
	}
}
