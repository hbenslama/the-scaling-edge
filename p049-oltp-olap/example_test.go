package olap_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p049-oltp-olap"
)

func Example() {
	cities := []string{"Lyon", "Paris", "Lille"}
	var rows []olap.Order
	for i := range 90_000 {
		rows = append(rows, olap.Order{
			ID: fmt.Sprint("cmd-", i), Email: "a@b.fr",
			City: cities[i%3], Seats: 2, AmountCts: 4500, Status: "paid",
		})
	}
	rev, cols := olap.Load(rows).RevenueByCity()
	fmt.Println("Paris :", rev["Paris"]/100, "€")
	fmt.Println("colonnes lues :", cols, "sur 8")
	// Output:
	// Paris : 1350000 €
	// colonnes lues : 3 sur 8
}
