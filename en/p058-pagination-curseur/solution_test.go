package cursor

import (
	"fmt"
	"slices"
	"sort"
	"testing"
)

// Solution to the exercise of entry P058. Statement and explanation:
// solutions/, at the root of the repository.

// Before returns the n rows that precede the cursor, in display order.
// SQL: WHERE (date, id) < ($1, $2) ORDER BY date DESC, id DESC LIMIT n, then reverse.
func Before(all []Event, cur string, n int) ([]Event, error) {
	first, err := decode(cur)
	if err != nil {
		return nil, err
	}
	end := sort.Search(len(all), func(k int) bool { return !less(all[k], first) })
	return all[max(0, end-n):end], nil
}

func TestPreviousPage(t *testing.T) {
	var all []Event
	for i := range 10 {
		all = append(all, Event{Date: "2027-03-01", ID: fmt.Sprintf("e%02d", i)})
	}
	p1, next, _ := After(all, "", 4)
	p2, _, _ := After(all, next, 4)
	back, err := Before(all, encode(p2[0]), 4) // cursor: the first row displayed
	if err != nil || !slices.Equal(back, p1) {
		t.Fatalf("%v %v", back, err)
	}
	if top, _ := Before(all, encode(p1[0]), 4); len(top) != 0 {
		t.Fatalf("before the first page: %v", top)
	}
}
