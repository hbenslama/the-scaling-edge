// Package gitops implements the P110 GitOps pattern from the book The
// Scaling Edge: an agent in the cluster pulls the desired state from the
// Git repository and constantly brings production back to it.
// Tested companion code: go test -race ./...
package gitops

import (
	"fmt"
	"sort"
)

// Agent runs in the cluster; nobody pushes to
// production.
type Agent struct {
	Synced string // last commit applied
}

// Reconcile aligns live with the desired state of commit rev and returns
// the actions taken.
func (a *Agent) Reconcile(rev string, want, live map[string]string) []string {
	var acts []string
	names := make([]string, 0, len(want))
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if live[n] != want[n] { // ① a gap, whatever its origin
			acts = append(acts, fmt.Sprintf("apply %s %s (found: %s)",
				n, want[n], orNone(live[n])))
			live[n] = want[n]
		}
	}
	for n := range live {
		if _, ok := want[n]; !ok { // ② not in the repository: pruned
			acts = append(acts, "prune "+n)
			delete(live, n)
		}
	}
	a.Synced = rev // ③ production matches this commit
	return acts
}

func orNone(s string) string {
	if s == "" {
		return "absent"
	}
	return s
}
