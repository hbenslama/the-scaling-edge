package vertical_test

import (
	"fmt"
	"strings"

	v "github.com/hbenslama/the-scaling-edge/en/p044-partitionnement-vertical"
)

func Example() {
	s := v.New()
	for i := range 1000 {
		s.Save(v.Hot{ID: fmt.Sprint("e", i), Title: "Jazz Night",
			Date: "2027-03-12", SeatsLeft: 800},
			v.Cold{Description: strings.Repeat("x", 4000),
				Program: strings.Repeat("y", 2500), Legal: "T&C"})
	}
	hot, all := s.Bytes()
	fmt.Printf("list: %d KB read instead of %d KB\n", hot/1024, all/1024)
	// Output: list: 31 KB read instead of 6381 KB
}
