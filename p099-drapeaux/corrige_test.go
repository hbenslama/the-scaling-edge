package flags

import (
	"fmt"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P099. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Planned : un drapeau, son responsable et sa date de retrait.
type Planned struct {
	Flag
	Owner  string
	Remove string // AAAA-MM-JJ, obligatoire
}

func Expired(all []Planned, today time.Time) []string {
	var out []string
	for _, f := range all {
		d, err := time.Parse(time.DateOnly, f.Remove)
		if err != nil || !today.Before(d.AddDate(0, 0, 1)) { // sans date : signalé aussi
			out = append(out, fmt.Sprintf("%s (%s, %q)", f.Name, f.Owner, f.Remove))
		}
	}
	return out
}

func TestExpiredFlagsAreReported(t *testing.T) {
	// Dans un vrai dépôt : la liste du code et time.Now(), et t.Fatal si la liste n'est pas vide.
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
