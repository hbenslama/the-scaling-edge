package vertical_test

import (
	"fmt"
	"strings"

	v "github.com/hbenslama/the-scaling-edge/p044-partitionnement-vertical"
)

func Example() {
	s := v.New()
	for i := range 1000 {
		s.Save(v.Hot{ID: fmt.Sprint("e", i), Title: "Nuit du jazz",
			Date: "2027-03-12", SeatsLeft: 800},
			v.Cold{Description: strings.Repeat("x", 4000),
				Program: strings.Repeat("y", 2500), Legal: "CGV"})
	}
	hot, all := s.Bytes()
	fmt.Printf("liste : %d Ko lus au lieu de %d Ko\n", hot/1024, all/1024)
	// Output: liste : 33 Ko lus au lieu de 6383 Ko
}
