package replication

import (
	"slices"
	"testing"
)

// Corrigé de l'exercice de la fiche P077. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Order : une commande écrite à Paris, avec sa position dans le journal.
type Order struct {
	LSN           int64
	ID, Key, Seat string // Key : clé d'idempotence du client
}

// Reconcile rejoue à Montréal ce qui n'avait pas été répliqué.
func Reconcile(paris []Order, applied int64, byKey, bySeat map[string]string) (replayed, conflicts []string) {
	for _, o := range paris {
		if o.LSN <= applied || byKey[o.Key] != "" {
			continue // déjà répliquée, ou refaite par le client après la bascule
		}
		if bySeat[o.Seat] != "" {
			conflicts = append(conflicts, o.ID) // place revendue : un humain tranche
			continue
		}
		byKey[o.Key], bySeat[o.Seat] = o.ID, o.ID
		replayed = append(replayed, o.ID)
	}
	return replayed, conflicts
}

func TestReconcileOrdersLeftInParis(t *testing.T) {
	paris := []Order{{1, "ord-1", "k1", "A1"}, {2, "ord-2", "k2", "A2"}, {3, "ord-3", "k3", "A3"}, {4, "ord-4", "k4", "A4"}}
	byKey := map[string]string{"k1": "ord-1", "k3": "ord-3b"}
	bySeat := map[string]string{"A1": "ord-1", "A3": "ord-3b", "A4": "ord-9"}
	replayed, conflicts := Reconcile(paris, 1, byKey, bySeat)
	if !slices.Equal(replayed, []string{"ord-2"}) || !slices.Equal(conflicts, []string{"ord-4"}) {
		t.Fatalf("%v %v", replayed, conflicts)
	}
	if again, _ := Reconcile(paris, 1, byKey, bySeat); len(again) != 0 {
		t.Fatalf("rejouable sans effet: %v", again)
	}
}
