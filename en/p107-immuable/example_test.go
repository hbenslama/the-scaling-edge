package immutable_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p107-immuable"
)

func Example() {
	golden := map[string]string{"img-41": "a1f3"}
	fleet := []immutable.Instance{
		{Name: "api-1", Image: "img-41", Sum: "a1f3"},
		{Name: "api-2", Image: "img-41", Sum: "9c0e"}, // changed over SSH
		{Name: "api-3", Image: "img-41", Sum: "a1f3"},
	}
	fmt.Println("drift:", immutable.Drift(fleet, golden))
	for _, s := range immutable.Roll(fleet, "img-42", 2) {
		fmt.Println(s)
	}
	// Output:
	// drift: [api-2]
	// launch api-1-img-42 from img-42
	// launch api-2-img-42 from img-42
	// wait for health probes
	// retire api-1
	// retire api-2
	// launch api-3-img-42 from img-42
	// wait for health probes
	// retire api-3
}
