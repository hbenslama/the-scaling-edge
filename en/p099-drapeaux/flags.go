// Package flags implements the P099 Feature Flags pattern from the book
// The Scaling Edge: a feature is enabled per customer, per plan or by
// percentage, without redeploying, and is switched off in one move.
// Tested companion code: go test -race ./...
package flags

import "hash/fnv"

type Context struct {
	Tenant, User, Plan string
}

type Flag struct {
	Name    string
	Killed  bool            // kill switch
	Tenants map[string]bool // forced for these clients
	Plans   map[string]bool // or for these plans
	Percent uint32          // or for this percentage of users
}

// On decides, in a fixed order, whether the feature is active.
func (f Flag) On(c Context) bool {
	if f.Killed {
		return false // ① the kill switch overrides everything
	}
	if f.Tenants[c.Tenant] || f.Plans[c.Plan] {
		return true // ② explicit targeting
	}
	h := fnv.New32a()
	h.Write([]byte(f.Name + ":" + c.User)) // ③ stable per user
	return h.Sum32()%100 < f.Percent
}
