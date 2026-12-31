package noisy

import (
	"strings"
	"testing"
)

// Solution to the exercise of entry P095. Statement and explanation:
// solutions/, at the root of the repository.

// Weighted gives Pro customers Weight turns in a row, one to the others.
type Weighted struct {
	FairQueue
	Weight map[string]int
	left   int
}

func (q *Weighted) Next() (tenant, job string, ok bool) {
	if len(q.order) == 0 {
		return "", "", false
	}
	n := len(q.order)
	tenant, job, ok = q.FairQueue.Next()
	if q.left == 0 {
		q.left = max(1, q.Weight[tenant])
	}
	if q.left--; len(q.order) < n {
		q.left = 0 // queue emptied: the remaining turn is lost
	} else if q.left > 0 {
		q.next-- // stay on the same customer
	}
	return tenant, job, ok
}

func TestProGetsTwoTurns(t *testing.T) {
	q := &Weighted{Weight: map[string]int{"pro": 2}}
	for i := range 4 {
		for _, c := range []string{"a", "pro", "b"} {
			if c == "pro" || i < 2 {
				q.Push(c, "job")
			}
		}
	}
	var got []string
	for c, _, ok := q.Next(); ok; c, _, ok = q.Next() {
		got = append(got, c)
	}
	if s := strings.Join(got, " "); s != "a pro pro b a pro pro b" {
		t.Fatal(s)
	}
}
