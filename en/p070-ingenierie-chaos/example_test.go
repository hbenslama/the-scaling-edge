package chaos_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p070-ingenierie-chaos"
)

// shop simulates the order success rate depending on the injected failure.
type shop struct {
	recosDown, fallback bool
}

func (s *shop) success() float64 {
	if s.recosDown && !s.fallback {
		return 0.62 // the concert page returns 500
	}
	return 0.995
}

func Example() {
	for _, fb := range []bool{true, false} {
		s := &shop{fallback: fb}
		e := chaos.Experiment{
			Name: "recommendations cut off", Expect: 0.99, AbortAt: 0.9,
			Measure:  s.success,
			Inject:   func() { s.recosDown = true },
			Rollback: func() { s.recosDown = false },
			Rounds:   5,
		}
		fmt.Println("fallback", fb, ":", e.Run(), "| restored:", !s.recosDown)
	}
	// Output:
	// fallback true : hypothesis held: 99.5% at worst | restored: true
	// fallback false : aborted: 62.0% success | restored: true
}
