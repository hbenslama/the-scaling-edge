package human_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p128-humain-boucle"
)

func Example() {
	now := time.Date(2026, 11, 7, 9, 0, 0, 0, time.UTC)
	q := &human.Queue{
		Approvers: map[string]bool{"lea": true, "agent-report": true},
		Run:       func(human.Action) error { return nil },
		Log:       func(s string) { fmt.Println(s) },
	}
	q.Propose(human.Action{ID: "a1", By: "agent-report",
		What: "read the list of buyers", Risk: 0})
	q.Propose(human.Action{ID: "a2", By: "agent-report",
		What: "send 1,240 emails", Risk: 2,
		Expires: now.Add(2 * time.Hour)})
	fmt.Println(q.Approve("a2", "agent-report", now))
	fmt.Println(q.Approve("a2", "lea", now.Add(3*time.Hour)))
	fmt.Println(q.Approve("a2", "lea", now.Add(30*time.Minute)))
	fmt.Println(q.Approve("a2", "lea", now.Add(31*time.Minute)))
	// Output:
	// a1: executed, without approval
	// a2: waiting, "send 1,240 emails"
	// the requester cannot approve
	// action expired, propose again
	// a2: executed, approved by lea
	// <nil>
	// already executed
}
