package cell_test

import (
	"fmt"

	cell "github.com/hbenslama/the-scaling-edge/en/p009-architecture-cellulaire"
)

func Example() {
	r := cell.NewRouter(
		cell.Cell{ID: "cell-1", Max: 2, Healthy: true},
		cell.Cell{ID: "cell-2", Max: 2, Healthy: true},
	)
	for _, org := range []string{"festival-nord", "opera-lyon"} {
		id, _ := r.Route(org)
		fmt.Println(org, "->", id)
	}
	r.SetHealthy("cell-1", false) // failed deployment in cell-1
	a, _ := r.Route("festival-nord")
	b, _ := r.Route("theatre-lille")
	fmt.Println("festival-nord stays in", a, "; theatre-lille ->", b)
	_, err := r.Route("zenith-paris")
	fmt.Println(err)
	// Output:
	// festival-nord -> cell-1
	// opera-lyon -> cell-2
	// festival-nord stays in cell-1 ; theatre-lille -> cell-2
	// cell: no cell available
}
