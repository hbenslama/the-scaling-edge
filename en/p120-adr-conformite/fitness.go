// Package fitness implements the P120 Architecture Decisions and
// Fitness Functions pattern from the book The Scaling Edge: a decision
// written in an ADR becomes a test that fails as soon as the code moves
// away from it.
// Tested companion code: go test -race ./...
package fitness

import (
	"fmt"
	"sort"
	"strings"
)

// Rule: a package that must not depend on another, and the ADR
// that decided it.
type Rule struct {
	From, To, ADR string
}

// Check returns the violations, sorted, with the ADR to reread.
func Check(imports map[string][]string, rules []Rule) []string {
	var out []string
	for pkg, deps := range imports {
		for _, d := range deps {
			for _, r := range rules {
				if strings.HasPrefix(pkg, r.From) &&
					strings.HasPrefix(d, r.To) { // ① forbidden dependency
					out = append(out, fmt.Sprintf("%s imports %s (%s)",
						pkg, d, r.ADR))
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// Cycle looks for a circular dependency between packages.
func Cycle(imports map[string][]string) []string {
	state := map[string]int{} // 0 unknown, 1 in progress, 2 done
	var path []string
	var visit func(string) []string
	visit = func(p string) []string {
		if state[p] == 1 { // ② we are back on a package in progress
			i := indexOf(path, p)
			return append(append([]string{}, path[i:]...), p)
		}
		if state[p] == 2 {
			return nil
		}
		state[p] = 1
		path = append(path, p)
		for _, d := range imports[p] {
			if c := visit(d); c != nil {
				return c
			}
		}
		path = path[:len(path)-1]
		state[p] = 2
		return nil
	}
	keys := make([]string, 0, len(imports))
	for k := range imports {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if c := visit(k); c != nil {
			return c
		}
	}
	return nil
}

func indexOf(s []string, v string) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}
