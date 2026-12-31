// Package flags implémente le pattern P099 Drapeaux de fonctionnalité du
// livre The Scaling Edge : une fonction s'active par client, par offre ou
// par pourcentage, sans redéploiement, et se coupe d'un geste.
// Code compagnon testé : go test -race ./...
package flags

import "hash/fnv"

type Context struct {
	Tenant, User, Plan string
}

type Flag struct {
	Name    string
	Killed  bool            // coupure d'urgence
	Tenants map[string]bool // forcé pour ces clients
	Plans   map[string]bool // ou pour ces offres
	Percent uint32          // ou pour ce pourcentage d'utilisateurs
}

// On décide, dans un ordre fixe, si la fonction est active.
func (f Flag) On(c Context) bool {
	if f.Killed {
		return false // ① la coupure l'emporte sur tout
	}
	if f.Tenants[c.Tenant] || f.Plans[c.Plan] {
		return true // ② ciblage explicite
	}
	h := fnv.New32a()
	h.Write([]byte(f.Name + ":" + c.User)) // ③ stable par utilisateur
	return h.Sum32()%100 < f.Percent
}
