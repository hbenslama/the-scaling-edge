package level_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p024-lissage-charge"
)

func Example() {
	// 10 h 00 : ouverture des ventes. 200 000 personnes arrivent,
	// la billetterie en accepte 500 par minute.
	var room level.Room
	first := room.Join()
	for range 199_998 {
		room.Join()
	}
	last := room.Join()

	room.Advance(500) // 10 h 01
	fmt.Println("premier :", room.Ahead(first), "devant lui")
	fmt.Println("dernier :", room.Ahead(last), "devant lui")
	fmt.Println("attente estimée :", room.Ahead(last)/500, "minutes")
	// Output:
	// premier : 0 devant lui
	// dernier : 199500 devant lui
	// attente estimée : 399 minutes
}
