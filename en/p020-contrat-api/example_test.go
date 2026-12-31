package versioning_test

import (
	"fmt"

	v "github.com/hbenslama/the-scaling-edge/en/p020-contrat-api"
)

func Example() {
	// The business code only knows the most recent shape.
	latest := map[string]any{
		"id": "e42", "venue": "Olympia",
		"price": map[string]any{"amount": 3950, "currency": "EUR"},
	}
	// App 3.2, installed in 2025, pinned version 2025-11-01.
	for _, pinned := range v.Known {
		b, _ := v.Render(latest, pinned, v.Changes, v.Known)
		fmt.Printf("%s  price %v  venue %v\n", pinned, b["price"],
			b["venue"] != nil)
	}
	// Output:
	// 2025-11-01  price 3950  venue false
	// 2026-03-01  price map[amount:3950 currency:EUR]  venue false
	// 2026-09-15  price map[amount:3950 currency:EUR]  venue true
}
