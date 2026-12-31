// Package leastpriv implements the P085 Least Privilege pattern from the
// book The Scaling Edge: deny by default, explicit and narrow permissions,
// explicit deny first, and a hunt for unused rights.
// Tested companion code: go test -race ./...
package leastpriv

import "path"

type Statement struct {
	Allow     bool
	Actions   []string
	Resources []string // patterns: tickets/*
}

func match(patterns []string, s string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, s); ok {
			return true
		}
	}
	return false
}

// Allowed follows the IAM policy evaluation logic.
func Allowed(policy []Statement, action, resource string) bool {
	allowed := false // ① nothing is allowed by default
	for _, s := range policy {
		if !match(s.Actions, action) || !match(s.Resources, resource) {
			continue
		}
		if !s.Allow {
			return false // ② an explicit deny always wins
		}
		allowed = true
	}
	return allowed
}

// Unused lists actions granted but never used: to remove.
func Unused(granted []string, used map[string]bool) []string {
	var out []string
	for _, a := range granted {
		if !used[a] {
			out = append(out, a) // ③ an unused right is a free risk
		}
	}
	return out
}
