package autoscaling

import (
	"math"
	"testing"
	"time"
)

// Solution to the exercise of entry P103. Statement and explanation:
// solutions/, at the root of the repository.

// ForQueue : enough instances to drain the queue within the promised delay.
func ForQueue(waiting int, perInstance float64, within time.Duration) int {
	return int(math.Ceil(float64(waiting) / (perInstance * within.Seconds())))
}

func TestTheLargestSignalWins(t *testing.T) {
	desired := func(waiting int, cpu float64) int {
		p := &Policy{Target: 0.6, Min: 2, Max: 50, Window: 1}
		return min(p.Max, max(p.Desired(10, cpu), ForQueue(waiting, 5, time.Minute)))
	}
	for _, c := range []struct {
		waiting int
		cpu     float64
		want    int
	}{
		{9_000, 0.20, 30},   // consumers waiting on a third party: low CPU, long queue
		{0, 0.90, 15},       // the opposite
		{0, 0.10, 2},        // floor
		{900_000, 0.20, 50}, // ceiling, which protects the database
	} {
		if got := desired(c.waiting, c.cpu); got != c.want {
			t.Errorf("%d messages, CPU %.0f %%: %d", c.waiting, 100*c.cpu, got)
		}
	}
}
