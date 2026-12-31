package depth_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p084-defense-profondeur"
)

func Example() {
	// A compromised internal workstation, with the stolen token of a support agent.
	attack := depth.Request{TokenValid: true, Role: "support",
		Action: "export", Rows: 2_000_000}

	layers := depth.Scena()
	by, _ := depth.Evaluate(layers, attack)
	fmt.Println("stopped by:", by)

	layers[2].Enabled = false // a mistake in the authorization configuration
	by, _ = depth.Evaluate(layers, attack)
	fmt.Println("failing authorization, stopped by:", by)
	// Output:
	// stopped by: authorization: admin role for export
	// failing authorization, stopped by: volume: 1,000 rows at most
}
