package runbooks

import (
	"testing"
	"time"
)

// Solution to the exercise of entry P117. Statement and explanation:
// solutions/, at the root of the repository.

// Daily limits the number of actions per day, all causes together.
type Daily struct {
	Max  int
	day  string
	used int
}

func (d *Daily) Run(rb *Runbook, now time.Time) string {
	if day := now.Format(time.DateOnly); day != d.day {
		d.day, d.used = day, 0
	}
	if d.used >= d.Max {
		return rb.Name + ": daily limit reached, escalate"
	}
	before := rb.last
	out := rb.Run(now)
	if rb.last != before { // an action was really attempted
		d.used++
	}
	return out
}

func TestThreeActionsPerDay(t *testing.T) {
	fixes, sick := 0, true
	rb := &Runbook{Name: "pool", Cooldown: time.Minute,
		Diagnose: func() (bool, string) { return sick, "pool" }, Fix: func() error { fixes++; return nil }}
	d := &Daily{Max: 3}
	now := time.Date(2027, 3, 1, 8, 0, 0, 0, time.UTC)
	sick = false
	d.Run(rb, now) // negative diagnosis: uses nothing
	sick = true
	for range 5 {
		now = now.Add(time.Hour)
		d.Run(rb, now)
	}
	if fixes != 3 {
		t.Fatal(fixes)
	}
	d.Run(rb, now.AddDate(0, 0, 1))
	if fixes != 4 {
		t.Fatal(fixes)
	}
}
