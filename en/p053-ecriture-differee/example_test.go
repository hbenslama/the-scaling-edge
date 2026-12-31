package behind_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p053-ecriture-differee"
)

func Example() {
	writes, rows := 0, 0
	c := behind.New(1000, func(b map[string]int) error {
		writes++
		rows += len(b)
		return nil
	})
	events := []string{"e41", "e42", "e43"}
	for i := range 30_000 {
		c.Add(events[i%3], 1)
	}
	c.Flush() // the timer, every 5 seconds
	fmt.Println("30000 views:", writes, "write,", rows, "rows")
	// Output:
	// 30000 views: 1 write, 3 rows
}
