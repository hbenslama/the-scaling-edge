package immuable_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p107-immuable"
)

func Example() {
	golden := map[string]string{"img-41": "a1f3"}
	fleet := []immuable.Instance{
		{Name: "api-1", Image: "img-41", Sum: "a1f3"},
		{Name: "api-2", Image: "img-41", Sum: "9c0e"}, // modifiée en SSH
		{Name: "api-3", Image: "img-41", Sum: "a1f3"},
	}
	fmt.Println("dérive :", immuable.Drift(fleet, golden))
	for _, s := range immuable.Roll(fleet, "img-42", 2) {
		fmt.Println(s)
	}
	// Output:
	// dérive : [api-2]
	// lancer api-1-img-42 depuis img-42
	// lancer api-2-img-42 depuis img-42
	// attendre les sondes de santé
	// retirer api-1
	// retirer api-2
	// lancer api-3-img-42 depuis img-42
	// attendre les sondes de santé
	// retirer api-3
}
