package plog

import (
	"fmt"
	"testing"
)

// Corrigé de l'exercice de la fiche P039. Énoncé et explication :
// corriges/, à la racine du dépôt.

func TestTwelveToTwentyFourPartitions(t *testing.T) {
	moved := 0
	small, large := New(12), New(24)
	for i := range 1000 {
		k := fmt.Sprint("ord-", i)
		if a, b := small.Partition(k), large.Partition(k); a != b {
			moved++
			if b != a+12 { // h mod 24 vaut h mod 12, ou h mod 12 + 12
				t.Fatalf("%s: %d -> %d", k, a, b)
			}
		}
	}
	if moved < 400 || moved > 600 {
		t.Fatalf("%d clés déplacées sur 1000", moved)
	}
}
