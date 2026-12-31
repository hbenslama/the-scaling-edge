// Package leastpriv implémente le pattern P085 Moindre privilège du livre
// The Scaling Edge : refus par défaut, autorisations explicites et
// étroites, refus explicite prioritaire, et chasse aux droits inutilisés.
// Code compagnon testé : go test -race ./...
package leastpriv

import "path"

type Statement struct {
	Allow     bool
	Actions   []string
	Resources []string // motifs : tickets/*
}

func match(patterns []string, s string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, s); ok {
			return true
		}
	}
	return false
}

// Allowed suit la logique d'évaluation des politiques IAM.
func Allowed(policy []Statement, action, resource string) bool {
	allowed := false // ① rien n'est permis par défaut
	for _, s := range policy {
		if !match(s.Actions, action) || !match(s.Resources, resource) {
			continue
		}
		if !s.Allow {
			return false // ② un refus explicite l'emporte toujours
		}
		allowed = true
	}
	return allowed
}

// Unused liste les actions accordées mais jamais utilisées : à retirer.
func Unused(granted []string, used map[string]bool) []string {
	var out []string
	for _, a := range granted {
		if !used[a] {
			out = append(out, a) // ③ un droit inutile est un risque gratuit
		}
	}
	return out
}
