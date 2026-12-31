package runbooks_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p117-runbooks"
)

func Example() {
	waiting := 42
	rb := &runbooks.Runbook{
		Name: "PostgreSQL pool saturated",
		Diagnose: func() (bool, string) {
			if waiting > 0 {
				return true, fmt.Sprintf("%d requests waiting", waiting)
			}
			return false, "no wait"
		},
		Fix: func() error {
			waiting = 0 // close the connections idle for more than 5 min
			return nil
		},
		Cooldown: 30 * time.Minute,
	}
	t := time.Date(2026, 11, 6, 20, 10, 0, 0, time.UTC)
	fmt.Println(rb.Run(t))
	waiting = 37 // the problem comes back
	fmt.Println(rb.Run(t.Add(12 * time.Minute)))
	// Output:
	// PostgreSQL pool saturated: 42 requests waiting, fixed
	// PostgreSQL pool saturated: already applied 12m0s ago, escalate
}
