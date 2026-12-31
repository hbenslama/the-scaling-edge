package batches_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p130-lots"
)

func Example() {
	var items []batches.Item
	for i := range 2500 { // show descriptions to translate
		items = append(items, batches.Item{ID: fmt.Sprintf("spec-%04d", i)})
	}
	seen := map[string]bool{}
	submit := func(b []batches.Item) (map[string]string, []batches.Item) {
		done := map[string]string{}
		var failed []batches.Item
		for i, it := range b {
			if i%100 == 7 && !seen[it.ID] { // 1% of failures on the 1st attempt
				seen[it.ID] = true
				failed = append(failed, it)
				continue
			}
			done[it.ID] = "translated"
		}
		return done, failed
	}
	res, left := batches.Process(items, 1000, 2, submit,
		func(s string) { fmt.Println(s) })
	fmt.Println(len(res), "translated,", len(left), "failed")
	// Output:
	// pass 1, batch 1: 990 done, 10 failed
	// pass 1, batch 2: 990 done, 10 failed
	// pass 1, batch 3: 495 done, 5 failed
	// pass 2, batch 1: 25 done, 0 failed
	// 2500 translated, 0 failed
}
