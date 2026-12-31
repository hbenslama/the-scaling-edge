package level

import (
	"testing"
	"time"
)

// Solution to the exercise of entry P024. Statement and explanation:
// solutions/, at the root of the repository.

// Meter counts the admissions of the last five minutes, one slot per minute.
type Meter struct {
	slots [5]int
	last  int64 // minute of the last update
}

func (m *Meter) roll(now time.Time) {
	cur := now.Unix() / 60
	for i := max(m.last+1, cur-4); i <= cur; i++ {
		m.slots[i%5] = 0
	}
	m.last = max(m.last, cur)
}

func (m *Meter) Add(now time.Time, n int) { m.roll(now); m.slots[now.Unix()/60%5] += n }

// Estimate returns the wait for a given rank, false if the rate is unknown.
func (m *Meter) Estimate(now time.Time, ahead int) (time.Duration, bool) {
	m.roll(now)
	total := 0
	for _, n := range m.slots {
		total += n
	}
	if total == 0 {
		return 0, false
	}
	return time.Duration(float64(ahead) / float64(total) * float64(5*time.Minute)), true
}

func TestEstimateFollowsTheRecentRate(t *testing.T) {
	now := time.Unix(60_000, 0)
	var m Meter
	if _, ok := m.Estimate(now, 10); ok {
		t.Fatal("no rate measured: promise nothing")
	}
	for i := range 5 {
		m.Add(now.Add(time.Duration(i)*time.Minute), 100)
	}
	now = now.Add(4 * time.Minute)
	var r Room
	for range 700 {
		r.Join()
	}
	r.Advance(500)
	if d, _ := m.Estimate(now, r.Ahead(700)); d != 2*time.Minute { // 200 people at 100/min
		t.Fatal(d)
	}
	if _, ok := m.Estimate(now.Add(6*time.Minute), 10); ok {
		t.Fatal("the measurement is over five minutes old")
	}
}
