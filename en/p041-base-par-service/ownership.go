// Package ownership implements the P041 Database per Service pattern from
// the book The Scaling Edge: each table has one owner, and a test refuses
// any query from a service on another service's tables.
// Tested companion code: go test -race ./...
package ownership

import (
	"regexp"
	"strings"
)

// tableRe finds the tables after FROM, JOIN, INTO and UPDATE.
var tableRe = regexp.MustCompile(`(?i)\b(?:from|join|into|update)\s+` +
	`([a-z_][a-z0-9_]*)(?:\.([a-z_][a-z0-9_]*))?`)

// Violation: a service touches a table that is not its own.
type Violation struct{ Service, Table, Owner string }

// Check compares each query's tables with their owner.
func Check(service string, queries []string,
	owner map[string]string) []Violation {
	var out []Violation
	for _, q := range queries {
		for _, m := range tableRe.FindAllStringSubmatch(q, -1) {
			t := strings.ToLower(m[1])
			if m[2] != "" { // ① schema.table: the schema names the service
				if t != service {
					out = append(out, Violation{service, m[2], t})
				}
				continue
			}
			o, ok := owner[t]
			if !ok || o != service { // ② unknown or foreign: rejected
				out = append(out, Violation{service, t, o})
			}
		}
	}
	return out
}
