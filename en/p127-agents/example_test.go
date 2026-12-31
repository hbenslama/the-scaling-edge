package agents_test

import (
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p127-agents"
)

func Example() {
	tries := 0
	sup := agents.Supervisor{
		MaxSteps: 6,
		Log:      func(s string) { fmt.Println(s) },
		Agents: map[string]agents.Agent{
			"ticketing": func(string, map[string]string) (string, error) {
				return "1,240 buyers", nil
			},
			"writing": func(_ string, st map[string]string) (string, error) {
				tries++
				if tries == 1 {
					return "", errors.New("deadline exceeded")
				}
				return "email ready for " + st["ticketing"], nil
			},
		},
	}
	plan := []agents.Step{
		{Agent: "ticketing", Task: "list the buyers of the 14th"},
		{Agent: "writing", Task: "write the postponement announcement"},
		{Agent: "sending", Task: "send 1,240 emails",
			Irreversible: true},
		{Agent: "payment", Task: "open the refunds",
			Irreversible: true},
	}
	_, stopped, err := sup.Run(plan)
	fmt.Println("stopped at step", stopped+1, ":", err)
	// Output:
	// 1. list the buyers of the 14th (ticketing): 1,240 buyers
	// 2. write the postponement announcement (writing): email ready for 1,240 buyers
	// 3. send 1,240 emails: awaiting approval
	// stopped at step 3 : human approval required
}
