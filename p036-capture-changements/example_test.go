package cdc_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p036-capture-changements"
)

func Example() {
	// Le journal de la base de Billetel, que Scena ne peut pas modifier.
	wal := []cdc.Change{
		{LSN: 101, Table: "billets", Op: "c", Key: "BT-7",
			After: map[string]any{"etat": "A"}},
		{LSN: 102, Table: "logs_web", Op: "c", Key: "l-1"},
		{LSN: 103, Table: "billets", Op: "u", Key: "BT-7",
			After: map[string]any{"etat": "U"}},
	}
	c := &cdc.Connector{Tables: map[string]bool{"billets": true}}
	c.Poll(wal, func(ch cdc.Change) error {
		fmt.Println(ch.LSN, ch.Op, ch.Key, ch.After)
		return nil
	})
	fmt.Println("position :", c.Offset)
	// Output:
	// 101 c BT-7 map[etat:A]
	// 103 u BT-7 map[etat:U]
	// position : 103
}
