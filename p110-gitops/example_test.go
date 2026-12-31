package gitops_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p110-gitops"
)

func Example() {
	a := &gitops.Agent{}
	// Commit 9f3c du dépôt de configuration, fusionné après revue.
	want := map[string]string{"api": "v42", "export": "v17"}
	live := map[string]string{
		"api":    "v43-correctif", // modifié à la main cette nuit
		"export": "v17",
		"debug":  "v1", // lancé à la main
	}
	for _, act := range a.Reconcile("9f3c", want, live) {
		fmt.Println(act)
	}
	fmt.Println("synchronisé sur", a.Synced)
	// Output:
	// appliquer api v42 (trouvé : v43-correctif)
	// élaguer debug
	// synchronisé sur 9f3c
}
