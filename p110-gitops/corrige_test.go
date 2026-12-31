package gitops

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P110. Énoncé et explication :
// corriges/, à la racine du dépôt.

// SuspendedTooLong liste les applications dont la synchronisation est coupée depuis plus de max.
func SuspendedTooLong(since map[string]time.Time, max time.Duration, now time.Time) []string {
	var out []string
	for app, t := range since {
		if d := now.Sub(t); d > max {
			out = append(out, fmt.Sprintf("%s: synchronisation suspendue depuis %v", app, d))
		}
	}
	slices.Sort(out)
	return out
}

func TestSuspensionAlert(t *testing.T) {
	now := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	since := map[string]time.Time{"api": now.Add(-90 * time.Minute), "web": now.Add(-10 * time.Minute)}
	if got := SuspendedTooLong(since, time.Hour, now); len(got) != 1 || !strings.HasPrefix(got[0], "api") {
		t.Fatalf("%q", got)
	}
	delete(since, "api") // reprise : l'alerte s'éteint
	if got := SuspendedTooLong(since, time.Hour, now); got != nil {
		t.Fatalf("%q", got)
	}
}
