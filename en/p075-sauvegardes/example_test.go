package pitr_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p075-sauvegardes"
)

func Example() {
	at := func(h, m int) time.Time {
		return time.Date(2026, 11, 6, h, m, 0, 0, time.UTC)
	}
	snap := pitr.Snapshot{At: at(3, 0), Data: map[string]string{
		"ord-1": "paid", "ord-2": "paid",
	}}
	log := []pitr.Entry{
		{At: at(9, 15), Key: "ord-3", Val: "paid"},
		{At: at(13, 40), Key: "ord-4", Val: "paid"},
		// 2:02 pm: a cleanup script targets the wrong table.
		{At: at(14, 2), Key: "ord-1", Delete: true},
		{At: at(14, 2), Key: "ord-2", Delete: true},
		{At: at(14, 2), Key: "ord-3", Delete: true},
		{At: at(14, 2), Key: "ord-4", Delete: true},
	}
	now, _ := pitr.RestoreAt(snap, log, at(14, 5))
	before, _ := pitr.RestoreAt(snap, log, at(14, 1))
	fmt.Println("at 2:05 pm:", len(now), "orders")
	fmt.Println("restored at 2:01 pm:", len(before), "orders")
	// Output:
	// at 2:05 pm: 0 orders
	// restored at 2:01 pm: 4 orders
}
