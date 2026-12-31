package workers_test

import (
	"fmt"
	"time"

	w "github.com/hbenslama/the-scaling-edge/p023-consommateurs-concurrents"
)

func Example() {
	// Ouverture d'un festival : 1 400 billets à envoyer par seconde,
	// 50 ms par e-mail, consommateurs occupés à 70 % au plus.
	fmt.Println("pic :", w.Needed(1400, 50*time.Millisecond, 0.7))
	fmt.Println("nuit :", w.Needed(20, 50*time.Millisecond, 0.7))
	// Output:
	// pic : 100
	// nuit : 2
}
