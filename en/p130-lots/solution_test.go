package batches

import (
	"strings"
	"testing"
)

// Solution to the exercise of entry P130. Statement and explanation:
// solutions/, at the root of the repository.

// Capped refuses a batch whose estimated cost exceeds the limit, before sending it.
func Capped(maxCents float64, estimate func(Item) float64, submit Submit) Submit {
	return func(batch []Item) (map[string]string, []Item) {
		cost := 0.0
		for _, it := range batch {
			cost += estimate(it)
		}
		if cost > maxCents {
			return nil, batch // nothing is lost: the items come back as failed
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
	// A refused batch can be split again: only the outlier is left to look at.
	done, left = Process(left, 1, 0, submit, func(string) {})
	if len(done) != 1 || len(left) != 1 || left[0].ID != "c" {
		t.Fatalf("%v %v", done, left)
	}
}
