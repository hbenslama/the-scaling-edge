package gitops

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// Solution to the exercise of entry P110. Statement and explanation:
// solutions/, at the root of the repository.

// SuspendedTooLong lists the applications whose sync has been off for longer than max.
func SuspendedTooLong(since map[string]time.Time, max time.Duration, now time.Time) []string {
	var out []string
	for app, t := range since {
		if d := now.Sub(t); d > max {
			out = append(out, fmt.Sprintf("%s: sync suspended for %v", app, d))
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
	delete(since, "api") // resumed: the alert goes off
	if got := SuspendedTooLong(since, time.Hour, now); got != nil {
		t.Fatalf("%q", got)
	}
}
