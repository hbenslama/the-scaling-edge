package plog_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p039-journal-partitionne"
)

func Example() {
	log := plog.New(12)
	for _, v := range []string{"placed", "paid", "refunded"} {
		log.Append("ord-81", v) // same order, same partition
	}
	p := log.Partition("ord-81")
	read := func(group string) {
		for _, r := range log.Poll(group, p, 10) {
			fmt.Print(r.Offset, ":", r.Value, " ")
		}
		fmt.Println("←", group)
	}
	read("tickets")
	read("statistics") // another group rereads everything
	read("tickets")    // nothing new
	log.Seek("tickets", p, 1)
	read("tickets") // replay from position 1
	// Output:
	// 0:placed 1:paid 2:refunded ← tickets
	// 0:placed 1:paid 2:refunded ← statistics
	// ← tickets
	// 1:paid 2:refunded ← tickets
}
