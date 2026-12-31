package outbox

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"
)

// Corrigé de l'exercice de la fiche P035. Énoncé et explication :
// corriges/, à la racine du dépôt.

func TestKilledRelayLosesNothing(t *testing.T) {
	db := NewDB()
	const orders = 500
	for i := range orders {
		db.InTx(func(tx *Tx) error {
			tx.SaveOrder(fmt.Sprint("ord-", i), "paid")
			tx.Emit("orders", fmt.Sprint("ord-", i))
			return nil
		})
	}
	rng := rand.New(rand.NewPCG(1, 2))
	got := map[string]int{}
	killed := errors.New("killed")
	for deaths := 0; ; deaths++ {
		_, err := db.Relay(func(r Row) error {
			got[r.Payload]++ // ① le broker a bien reçu
			if rng.IntN(50) == 0 {
				return killed // ② le relais meurt avant de marquer la ligne
			}
			return nil
		})
		if err == nil {
			duplicates := 0
			for _, n := range got {
				duplicates += n - 1
			}
			t.Logf("%d arrêts brutaux, %d doublons", deaths, duplicates)
			if len(got) != orders || duplicates != deaths || deaths == 0 {
				t.Fatalf("reçus %d/%d, doublons %d", len(got), orders, duplicates)
			}
			return
		}
	}
}
