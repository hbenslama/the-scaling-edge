package tiers

import (
	"math"
	"testing"
)

// Solution to the exercise of entry P097. Statement and explanation:
// solutions/, at the root of the repository.

// WithMargin lets 10% more than the sold limit through, and reports it.
func WithMargin(sold, used int) (allowed, over bool) {
	hard := int(math.Ceil(float64(sold) * 1.1)) // rounded up: a limit of 1 becomes 2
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
