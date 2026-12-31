package plog

import (
	"fmt"
	"testing"
)

// Solution to the exercise of entry P039. Statement and explanation:
// solutions/, at the root of the repository.

func TestTwelveToTwentyFourPartitions(t *testing.T) {
	moved := 0
	small, large := New(12), New(24)
	for i := range 1000 {
		k := fmt.Sprint("ord-", i)
		if a, b := small.Partition(k), large.Partition(k); a != b {
			moved++
			if b != a+12 { // h mod 24 is h mod 12, or h mod 12 + 12
				t.Fatalf("%s: %d -> %d", k, a, b)
			}
		}
	}
	if moved < 400 || moved > 600 {
		t.Fatalf("%d keys moved out of 1000", moved)
	}
}
