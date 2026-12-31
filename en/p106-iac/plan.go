// Package iac implements the P106 Infrastructure as Code pattern from the
// book The Scaling Edge: the desired state, versioned in the repository,
// is compared with the actual state, and gives a plan reviewed before it
// is applied.
// Tested companion code: go test -race ./...
package iac

import (
	"fmt"
	"sort"
)

// Resource: a resource and its attributes, size=medium for example.
type Resource map[string]string

// Plan lists the changes, in a stable order for review.
func Plan(want, have map[string]Resource) []string {
	var plan []string
	for _, name := range keys(want) {
		cur, ok := have[name]
		if !ok { // ① missing: create
			plan = append(plan, "+ create "+name)
			continue
		}
		for _, k := range keys2(want[name]) { // ② attribute differs
			if cur[k] != want[name][k] {
				plan = append(plan, fmt.Sprintf(
					"~ change %s %s: %s, then %s",
					name, k, cur[k], want[name][k]))
			}
		}
	}
	for _, name := range keys(have) {
		if _, ok := want[name]; !ok { // ③ not in the code: delete
			plan = append(plan, "- delete "+name)
		}
	}
	return plan
}

func keys(m map[string]Resource) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func keys2(m Resource) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
