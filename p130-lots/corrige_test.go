package lots

import (
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P130. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Capped refuse un lot dont le coût estimé dépasse la limite, avant de l'envoyer.
func Capped(maxCents float64, estimate func(Item) float64, submit Submit) Submit {
	return func(batch []Item) (map[string]string, []Item) {
		cost := 0.0
		for _, it := range batch {
			cost += estimate(it)
		}
		if cost > maxCents {
			return nil, batch // rien n'est perdu : les éléments reviennent en échec
		}
		return submit(batch)
	}
}

func TestCostPerBatch(t *testing.T) {
	items := []Item{{"a", "short"}, {"b", "short"}, {"c", strings.Repeat("x", 1000)}, {"d", "short"}}
	sent := 0
	submit := Capped(100, func(it Item) float64 { return float64(len(it.Input)) }, func(b []Item) (map[string]string, []Item) {
		sent += len(b)
		done := map[string]string{}
		for _, it := range b {
			done[it.ID] = "ok"
		}
		return done, nil
	})
	done, left := Process(items, 2, 1, submit, func(string) {})
	if len(done) != 2 || len(left) != 2 || sent != 2 {
		t.Fatalf("%v %v %d", done, left, sent)
	}
	// Un lot refusé se redécoupe : seul l'élément hors norme reste à examiner.
	done, left = Process(left, 1, 0, submit, func(string) {})
	if len(done) != 1 || len(left) != 1 || left[0].ID != "c" {
		t.Fatalf("%v %v", done, left)
	}
}
