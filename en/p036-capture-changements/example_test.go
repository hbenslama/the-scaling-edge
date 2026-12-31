package cdc_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p036-capture-changements"
)

func Example() {
	// The log of Billetel's database, which Scena cannot modify.
	wal := []cdc.Change{
		{LSN: 101, Table: "tickets", Op: "c", Key: "BT-7",
			After: map[string]any{"state": "A"}},
		{LSN: 102, Table: "logs_web", Op: "c", Key: "l-1"},
		{LSN: 103, Table: "tickets", Op: "u", Key: "BT-7",
			After: map[string]any{"state": "U"}},
	}
	c := &cdc.Connector{Tables: map[string]bool{"tickets": true}}
	c.Poll(wal, func(ch cdc.Change) error {
		fmt.Println(ch.LSN, ch.Op, ch.Key, ch.After)
		return nil
	})
	fmt.Println("position:", c.Offset)
	// Output:
	// 101 c BT-7 map[state:A]
	// 103 u BT-7 map[state:U]
	// position: 103
}
