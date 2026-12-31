package immutable

import (
	"strings"
	"testing"
)

// Solution to the exercise of entry P107. Statement and explanation:
// solutions/, at the root of the repository.

// Capacity replays a plan and returns the smallest number of instances in service.
func Capacity(steps []string, inService int) (lowest, extra int) {
	lowest, now, launched := inService, inService, 0
	for _, s := range steps {
		switch {
		case strings.HasPrefix(s, "launch"):
			launched++ // not ready yet: it does not count
			extra = max(extra, launched)
		case strings.HasPrefix(s, "wait"):
			now, launched = now+launched, 0
		default:
			now--
		}
		lowest = min(lowest, now)
	}
	return lowest, extra
}

func TestOneAtATime(t *testing.T) {
	fleet := []Instance{{Name: "api-1"}, {Name: "api-2"}, {Name: "api-3"}, {Name: "api-4"}}
	if low, extra := Capacity(Roll(fleet, "img-42", 1), 4); low != 4 || extra != 1 {
		t.Fatalf("batch of 1: %d, +%d", low, extra)
	}
	if low, extra := Capacity(Roll(fleet, "img-42", 4), 4); low != 4 || extra != 4 {
		t.Fatalf("batch of 4: you pay double: %d, +%d", low, extra)
	}
}
