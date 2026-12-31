package gitops_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p110-gitops"
)

func Example() {
	a := &gitops.Agent{}
	// Commit 9f3c of the configuration repository, merged after review.
	want := map[string]string{"api": "v42", "export": "v17"}
	live := map[string]string{
		"api":    "v43-hotfix", // changed by hand last night
		"export": "v17",
		"debug":  "v1", // started by hand
	}
	for _, act := range a.Reconcile("9f3c", want, live) {
		fmt.Println(act)
	}
	fmt.Println("synchronized on", a.Synced)
	// Output:
	// apply api v42 (found: v43-hotfix)
	// prune debug
	// synchronized on 9f3c
}
