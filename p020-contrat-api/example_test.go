package versioning_test

import (
	"fmt"

	v "github.com/hbenslama/the-scaling-edge/p020-contrat-api"
)

func Example() {
	// Le code métier ne connaît que la forme la plus récente.
	latest := map[string]any{
		"id": "e42", "venue": "Olympia",
		"price": map[string]any{"amount": 3950, "currency": "EUR"},
	}
	// L'application 3.2, installée en 2025, a figé la version 2025-11-01.
	for _, pinned := range v.Known {
		b, _ := v.Render(latest, pinned, v.Changes, v.Known)
		fmt.Printf("%s  prix %v  venue %v\n", pinned, b["price"],
			b["venue"] != nil)
	}
	// Output:
	// 2025-11-01  prix 3950  venue false
	// 2026-03-01  prix map[amount:3950 currency:EUR]  venue false
	// 2026-09-15  prix map[amount:3950 currency:EUR]  venue true
}
