package fitness

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// Solution to the exercise of entry P120. Statement and explanation:
// solutions/, at the root of the repository.

// ADR-014 : a service image weighs 150 MB at most. Named waivers only.
const maxImageMB = 150

func CheckImages(sizesMB map[string]int, waivers map[string]int) []string {
	var out []string
	for name, mb := range sizesMB {
		limit := max(maxImageMB, waivers[name])
		if mb > limit {
			out = append(out, fmt.Sprintf("%s: %d MB > %d (ADR-014)", name, mb, limit))
		}
	}
	sort.Strings(out)
	return out
}

func TestImageSizes(t *testing.T) {
	// In CI, the sizes come from "docker image inspect".
	sizes := map[string]int{"api": 38, "web": 151, "pdf": 420}
	got := CheckImages(sizes, map[string]int{"pdf": 450})
	if len(got) != 1 || !strings.HasPrefix(got[0], "web") {
		t.Fatalf("%q", got)
	}
}
