package boundaries

import (
	"slices"
	"testing"
	"time"
)

// Solution to the exercise of entry P004. Statement and explanation:
// solutions/, at the root of the repository.

// Exception : a known violation, tolerated until a date.
type Exception struct {
	From, To, File string
	Until          time.Time
}

// NewViolations removes known violations; an expired exception no longer protects.
func NewViolations(all []Violation, known []Exception, today time.Time) []Violation {
	return slices.DeleteFunc(slices.Clone(all), func(v Violation) bool {
		return slices.ContainsFunc(known, func(e Exception) bool {
			return e.From == v.From && e.To == v.To && e.File == v.File && today.Before(e.Until)
		})
	})
}

func TestOnlyNewViolationsFail(t *testing.T) {
	june := time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC)
	all := []Violation{{"ticketing", "billing", "ticketing/pay.go"}, {"catalog", "billing", "catalog/x.go"}}
	known := []Exception{{"ticketing", "billing", "ticketing/pay.go", june}}
	if got := NewViolations(all, known, june.AddDate(0, -1, 0)); len(got) != 1 || got[0].From != "catalog" {
		t.Fatalf("before the deadline: %+v", got)
	}
	if got := NewViolations(all, known, june.AddDate(0, 0, 1)); len(got) != 2 {
		t.Fatalf("after the deadline: %+v", got)
	}
}
