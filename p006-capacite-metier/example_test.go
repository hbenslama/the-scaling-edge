package cochange_test

import (
	"fmt"
	"strings"

	cc "github.com/hbenslama/the-scaling-edge/p006-capacite-metier"
)

// Les fichiers modifiés par commit viennent de :
// git log --name-only --format=%x00 --since=6.months
func Example() {
	commits := [][]string{
		{"modules/pricing/rules.go", "modules/ticketing/cart.go"},
		{"modules/pricing/promo.go", "modules/ticketing/cart.go"},
		{"modules/ticketing/seat.go", "modules/pricing/rules.go"},
		{"modules/catalog/event.go"},
		{"modules/catalog/venue.go", "modules/ticketing/seat.go"},
		{"modules/payments/stripe.go"},
	}
	moduleOf := func(f string) string {
		parts := strings.Split(f, "/")
		if len(parts) < 3 || parts[0] != "modules" {
			return ""
		}
		return parts[1]
	}
	for _, p := range cc.Couplings(commits, moduleOf, 0.2) {
		fmt.Printf("%s + %s : %d commits, %.0f %%\n",
			p.A, p.B, p.Shared, 100*p.Ratio)
	}
	// Output:
	// pricing + ticketing : 3 commits, 75 %
	// catalog + ticketing : 1 commits, 20 %
}
