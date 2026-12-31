package level_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p024-lissage-charge"
)

func Example() {
	// 10:00 a.m.: ticket sales open. 200,000 people arrive,
	// the ticketing system admits 500 per minute.
	var room level.Room
	first := room.Join()
	for range 199_998 {
		room.Join()
	}
	last := room.Join()

	room.Advance(500) // 10:01 a.m.
	fmt.Println("first:", room.Ahead(first), "ahead")
	fmt.Println("last:", room.Ahead(last), "ahead")
	fmt.Println("estimated wait:", room.Ahead(last)/500, "minutes")
	// Output:
	// first: 0 ahead
	// last: 199500 ahead
	// estimated wait: 399 minutes
}
