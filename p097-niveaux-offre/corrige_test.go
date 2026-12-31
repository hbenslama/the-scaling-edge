package tiers

import (
	"math"
	"testing"
)

// Corrigé de l'exercice de la fiche P097. Énoncé et explication :
// corriges/, à la racine du dépôt.

// WithMargin laisse passer 10 % de plus que la limite vendue, et le signale.
func WithMargin(sold, used int) (allowed, over bool) {
	hard := int(math.Ceil(float64(sold) * 1.1)) // arrondi au-dessus : une limite de 1 devient 2
	return used < hard, used >= sold
}

func TestTenPercentMargin(t *testing.T) {
	sold := Plans["pro"].RequestsPerMin // 1200
	for _, c := range []struct {
		used          int
		allowed, over bool
	}{{1199, true, false}, {1200, true, true}, {1319, true, true}, {1320, false, true}} {
		if a, o := WithMargin(sold, c.used); a != c.allowed || o != c.over {
			t.Errorf("%d: %v %v", c.used, a, o)
		}
	}
}
