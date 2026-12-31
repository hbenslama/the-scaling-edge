package hybrid

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"testing"
)

// Solution to the exercise of entry P124. Statement and explanation:
// solutions/, at the root of the repository.

// Rerank has the first ten scored by a slower, more accurate model.
func Rerank(ids []string, score func(id string) (float64, error)) []string {
	n := min(10, len(ids))
	top := slices.Clone(ids[:n])
	notes := map[string]float64{}
	for _, id := range top {
		s, err := score(id)
		if err != nil {
			return ids // model down: the merged ranking is still good
		}
		notes[id] = s
	}
	slices.SortStableFunc(top, func(a, b string) int { return cmp.Compare(notes[b], notes[a]) })
	return append(top, ids[n:]...)
}

func TestRerankTopTen(t *testing.T) {
	var ids []string
	for i := range 12 {
		ids = append(ids, fmt.Sprintf("d%02d", i))
	}
	calls := 0
	got := Rerank(ids, func(id string) (float64, error) {
		calls++
		if id == "d07" {
			return 0.9, nil
		}
		return 0.1, nil
	})
	if calls != 10 || got[0] != "d07" || got[1] != "d00" || got[11] != "d11" || len(got) != 12 {
		t.Fatalf("%d %v", calls, got)
	}
	if same := Rerank(ids, func(string) (float64, error) { return 0, errors.New("503") }); !slices.Equal(same, ids) {
		t.Fatalf("%v", same)
	}
}
