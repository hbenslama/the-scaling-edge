package outbox

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"
)

// Solution to the exercise of entry P035. Statement and explanation:
// solutions/, at the root of the repository.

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
			got[r.Payload]++ // ① the broker did receive it
			if rng.IntN(50) == 0 {
				return killed // ② the relay dies before marking the row
			}
			return nil
		})
		if err == nil {
			duplicates := 0
			for _, n := range got {
				duplicates += n - 1
			}
			t.Logf("%d kills, %d duplicates", deaths, duplicates)
			if len(got) != orders || duplicates != deaths || deaths == 0 {
				t.Fatalf("received %d/%d, duplicates %d", len(got), orders, duplicates)
			}
			return
		}
	}
}
