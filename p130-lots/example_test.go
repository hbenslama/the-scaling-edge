package lots_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p130-lots"
)

func Example() {
	var items []lots.Item
	for i := range 2500 { // fiches de spectacles à traduire
		items = append(items, lots.Item{ID: fmt.Sprintf("spec-%04d", i)})
	}
	seen := map[string]bool{}
	submit := func(b []lots.Item) (map[string]string, []lots.Item) {
		done := map[string]string{}
		var failed []lots.Item
		for i, it := range b {
			if i%100 == 7 && !seen[it.ID] { // 1 % d'échecs au 1er essai
				seen[it.ID] = true
				failed = append(failed, it)
				continue
			}
			done[it.ID] = "traduit"
		}
		return done, failed
	}
	res, left := lots.Process(items, 1000, 2, submit,
		func(s string) { fmt.Println(s) })
	fmt.Println(len(res), "traduites,", len(left), "en échec")
	// Output:
	// passe 1, lot 1 : 990 traités, 10 échecs
	// passe 1, lot 2 : 990 traités, 10 échecs
	// passe 1, lot 3 : 495 traités, 5 échecs
	// passe 2, lot 1 : 25 traités, 0 échecs
	// 2500 traduites, 0 en échec
}
