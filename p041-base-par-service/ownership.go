// Package ownership implémente le pattern P041 Base par service du livre
// The Scaling Edge : chaque table a un propriétaire, et un test refuse
// toute requête d'un service sur les tables d'un autre.
// Code compagnon testé : go test -race ./...
package ownership

import (
	"regexp"
	"strings"
)

// tableRe repère les tables après FROM, JOIN, INTO et UPDATE.
var tableRe = regexp.MustCompile(`(?i)\b(?:from|join|into|update)\s+` +
	`([a-z_][a-z0-9_]*)(?:\.([a-z_][a-z0-9_]*))?`)

// Violation : un service touche une table qui n'est pas à lui.
type Violation struct{ Service, Table, Owner string }

// Check compare les tables de chaque requête à leur propriétaire.
func Check(service string, queries []string,
	owner map[string]string) []Violation {
	var out []Violation
	for _, q := range queries {
		for _, m := range tableRe.FindAllStringSubmatch(q, -1) {
			t := strings.ToLower(m[1])
			if m[2] != "" { // ① schéma.table : le schéma désigne le service
				if t != service {
					out = append(out, Violation{service, m[2], t})
				}
				continue
			}
			o, ok := owner[t]
			if !ok || o != service { // ② inconnue ou étrangère : refus
				out = append(out, Violation{service, t, o})
			}
		}
	}
	return out
}
