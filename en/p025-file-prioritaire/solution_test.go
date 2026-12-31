package priority

import (
	"fmt"
	"slices"
	"testing"
)

// Solution to the exercise of entry P025. Statement and explanation:
// solutions/, at the root of the repository.

// ThreeLevels puts a critical queue ahead of Queues without starving it: at most Burst
// critical messages in a row while others wait.
type ThreeLevels struct {
	Burst    int
	critical []string
	streak   int
	rest     Queues
}

func (q *ThreeLevels) Pop() (string, bool) {
	if len(q.critical) > 0 && q.streak < q.Burst {
		m := q.critical[0]
		q.critical, q.streak = q.critical[1:], q.streak+1
		return m, true
	}
	q.streak = 0
	if m, ok := q.rest.Pop(); ok {
		return m, true
	}
	if len(q.critical) > 0 {
		m := q.critical[0]
		q.critical = q.critical[1:]
		return m, true
	}
	return "", false
}

func TestPasswordResetsGoFirst(t *testing.T) {
	q := &ThreeLevels{Burst: 3, rest: Queues{Every: 4}}
	q.rest.Push("ticket", true)
	q.rest.Push("newsletter", false)
	for i := range 5 {
		q.critical = append(q.critical, fmt.Sprint("reset-", i))
	}
	var got []string
	for m, ok := q.Pop(); ok; m, ok = q.Pop() {
		got = append(got, m)
	}
	want := []string{"reset-0", "reset-1", "reset-2", "ticket", "reset-3", "reset-4", "newsletter"}
	if !slices.Equal(got, want) {
		t.Fatalf("%v", got)
	}
}
