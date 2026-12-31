package audit_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p090-journal-audit"
)

func Example() {
	var l audit.Log
	l.Append("agent-17", "refund ord-81, €90")
	l.Append("agent-17", "export of 2,000 customers")
	l.Append("admin-2", "role change of agent-17")
	fmt.Println("intact:", l.Verify())

	// The agent tries to erase their trace.
	l.Entries[1].Action = "record viewed"
	fmt.Println("altered at entry:", l.Verify())
	// Output:
	// intact: -1
	// altered at entry: 1
}
