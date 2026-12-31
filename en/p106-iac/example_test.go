package iac_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p106-iac"
)

func Example() {
	want := map[string]iac.Resource{ // in the repository, reviewed
		"db/tickets":     {"size": "medium", "zones": "2"},
		"bucket/pdf":     {"versioning": "yes"},
		"cache/sessions": {"size": "small"},
	}
	have := map[string]iac.Resource{ // read from the provider
		"db/tickets":   {"size": "small", "zones": "2"},
		"bucket/pdf":   {"versioning": "yes"},
		"vm/test-paul": {"size": "large"},
	}
	for _, l := range iac.Plan(want, have) {
		fmt.Println(l)
	}
	// Output:
	// + create cache/sessions
	// ~ change db/tickets size: small, then medium
	// - delete vm/test-paul
}
