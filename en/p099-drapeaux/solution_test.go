package flags

import (
	"fmt"
	"testing"
	"time"
)

// Solution to the exercise of entry P099. Statement and explanation:
// solutions/, at the root of the repository.

// Planned : a flag, its owner and its removal date.
type Planned struct {
	Flag
	Owner  string
	Remove string // YYYY-MM-DD, required
}

func Expired(all []Planned, today time.Time) []string {
	var out []string
	for _, f := range all {
		d, err := time.Parse(time.DateOnly, f.Remove)
		if err != nil || !today.Before(d.AddDate(0, 0, 1)) { // no date: reported too
			out = append(out, fmt.Sprintf("%s (%s, %q)", f.Name, f.Owner, f.Remove))
		}
	}
	return out
}

func TestExpiredFlagsAreReported(t *testing.T) {
	// In a real repository: the list from the code and time.Now(), and t.Fatal if the list is not empty.
	all := []Planned{
		{Flag{Name: "new-payment"}, "checkout", "2027-03-31"},
		{Flag{Name: "old-search"}, "catalog", "2027-01-15"},
		{Flag{Name: "seat-map"}, "ticketing", ""},
	}
	if got := Expired(all, time.Date(2027, 3, 31, 18, 0, 0, 0, time.UTC)); len(got) != 2 {
		t.Fatalf("%v", got)
	}
	if got := Expired(all, time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC)); len(got) != 3 {
		t.Fatalf("%v", got)
	}
}
