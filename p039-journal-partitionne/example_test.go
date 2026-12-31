package plog_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p039-journal-partitionne"
)

func Example() {
	log := plog.New(12)
	for _, v := range []string{"placed", "paid", "refunded"} {
		log.Append("cmd-81", v) // même commande, même partition
	}
	p := log.Partition("cmd-81")
	read := func(group string) {
		for _, r := range log.Poll(group, p, 10) {
			fmt.Print(r.Offset, ":", r.Value, " ")
		}
		fmt.Println("←", group)
	}
	read("billets")
	read("statistiques") // un autre groupe relit tout
	read("billets")      // rien de nouveau
	log.Seek("billets", p, 1)
	read("billets") // rejeu à partir de la position 1
	// Output:
	// 0:placed 1:paid 2:refunded ← billets
	// 0:placed 1:paid 2:refunded ← statistiques
	// ← billets
	// 1:paid 2:refunded ← billets
}
