package behind_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p053-ecriture-differee"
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
	c.Flush() // le minuteur, toutes les 5 secondes
	fmt.Println("30000 vues :", writes, "écriture,", rows, "lignes")
	// Output:
	// 30000 vues : 1 écriture, 3 lignes
}
