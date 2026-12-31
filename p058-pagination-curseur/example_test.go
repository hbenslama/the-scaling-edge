package cursor_test

import (
	"fmt"
	"slices"

	"github.com/hbenslama/the-scaling-edge/p058-pagination-curseur"
)

func ids(es []cursor.Event) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.ID)
	}
	return out
}

func Example() {
	all := []cursor.Event{
		{"07-01", "e1"}, {"07-02", "e2"}, {"07-03", "e3"},
		{"07-04", "e4"}, {"07-05", "e5"}, {"07-06", "e6"},
	}
	p1, next, _ := cursor.After(all, "", 3)
	fmt.Println("page 1 :", ids(p1))

	// Un concert est ajouté en tête pendant la lecture.
	all = slices.Insert(all, 0, cursor.Event{"06-30", "e0"})

	fmt.Println("offset, page 2 :", ids(cursor.Offset(all, 3, 3)))
	p2, _, _ := cursor.After(all, next, 3)
	fmt.Println("curseur, page 2 :", ids(p2))
	// Output:
	// page 1 : [e1 e2 e3]
	// offset, page 2 : [e3 e4 e5]
	// curseur, page 2 : [e4 e5 e6]
}
