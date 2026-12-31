package cachesem

import "testing"

// Solution to the exercise of entry P122. Statement and explanation:
// solutions/, at the root of the repository.

// Pair : two questions, their similarity, and a human's judgment.
type Pair struct {
	Sim  float64
	Same bool
}

// Measure : at this threshold, share of wrong answers served and of good answers missed.
func Measure(pairs []Pair, threshold float64) (falsePos, missed float64) {
	served, wrong, same, lost := 0, 0, 0, 0
	for _, p := range pairs {
		hit := p.Sim >= threshold
		if hit {
			served++
			if !p.Same {
				wrong++
			}
		}
		if p.Same {
			same++
			if !hit {
				lost++
			}
		}
	}
	return float64(wrong) / float64(max(1, served)), float64(lost) / float64(max(1, same))
}

// Lowest returns the lowest threshold that meets the false positive limit.
func Lowest(pairs []Pair, maxFalse float64) float64 {
	best := 1.0
	for c := 100; c >= 50; c-- {
		th := float64(c) / 100
		if fp, _ := Measure(pairs, th); fp > maxFalse {
			break
		}
		best = th
	}
	return best
}

func TestThresholdFromOneHundredPairs(t *testing.T) {
	var pairs []Pair
	for i := range 50 { // made-up set: replace it with your hundred annotated pairs
		pairs = append(pairs, Pair{0.85 + float64(i)*0.003, true}, Pair{0.45 + float64(i)*0.01, false})
	}
	for _, th := range []float64{0.80, 0.90, 0.95} {
		fp, missed := Measure(pairs, th)
		t.Logf("%.2f: %.0f %% / %.0f %%", th, 100*fp, 100*missed)
	}
	th := Lowest(pairs, 0.01)
	if fp, _ := Measure(pairs, th); fp > 0.01 || th < 0.93 || th > 0.95 {
		t.Fatalf("%.2f %.3f", th, fp)
	}
}
