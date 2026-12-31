package leader_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p067-election-chef"
)

func Example() {
	var lease leader.Lease
	var store leader.Store
	t0 := time.Unix(0, 0)
	ttl := 10 * time.Second

	ta, _ := lease.TryAcquire("api-a", t0, ttl)
	_, ok := lease.TryAcquire("api-b", t0.Add(time.Second), ttl)
	fmt.Println("a leader, token", ta, "| b refused:", !ok)

	// api-a freezes for 15 s (garbage collector pause); its lease expires.
	tb, _ := lease.TryAcquire("api-b", t0.Add(12*time.Second), ttl)
	fmt.Println("b leader, token", tb, "| reminders:",
		store.Write(tb, "reminders sent by b"))
	fmt.Println("a wakes up:", store.Write(ta, "reminders sent by a"))
	// Output:
	// a leader, token 1 | b refused: true
	// b leader, token 2 | reminders: <nil>
	// a wakes up: stale token
}
