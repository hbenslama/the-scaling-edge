package boundaries

import (
	"slices"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P004. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Exception : une violation connue, tolérée jusqu'à une date.
type Exception struct {
	From, To, File string
	Until          time.Time
}

// NewViolations retire les violations connues ; une exception expirée ne protège plus.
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
		t.Fatalf("avant l'échéance: %+v", got)
	}
	if got := NewViolations(all, known, june.AddDate(0, 0, 1)); len(got) != 2 {
		t.Fatalf("après l'échéance: %+v", got)
	}
}
