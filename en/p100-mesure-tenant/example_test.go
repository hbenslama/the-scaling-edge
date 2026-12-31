package metering_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p100-mesure-tenant"
)

func Example() {
	var m metering.Meter
	m.Record("city-of-paris", "cpu-s", 400_000)
	m.Record("grand-festival", "cpu-s", 1_500_000)
	m.Record("small-venue", "cpu-s", 100_000)

	revenue := map[string]float64{
		"city-of-paris": 6000, "grand-festival": 990, "small-venue": 49,
	}
	for _, l := range m.Margins("cpu-s", 4000, revenue) {
		fmt.Printf("%-15s cost €%5.0f, revenue €%5.0f, margin €%6.0f\n",
			l.Tenant, l.Cost, l.Revenue, l.Revenue-l.Cost)
	}
	// Output:
	// grand-festival  cost € 3000, revenue €  990, margin € -2010
	// small-venue     cost €  200, revenue €   49, margin €  -151
	// city-of-paris   cost €  800, revenue € 6000, margin €  5200
}
