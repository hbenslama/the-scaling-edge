// Package stamps implémente le pattern P010 Tampons de déploiement du livre
// The Scaling Edge : un catalogue de tampons, chacun une installation
// complète, et la règle qui choisit où accueillir un nouvel organisateur.
// Code compagnon testé : go test -race ./...
package stamps

import (
	"errors"
	"slices"
)

// Stamp : une installation complète de Scena dans une région.
type Stamp struct {
	ID        string
	Region    string // "eu-west", "ca-central"...
	Ring      int    // 0 : reçoit les versions en premier
	Dedicated string // non vide : réservé à un seul organisateur
	Tenants   int
	Max       int
}

// Request : ce qu'un nouvel organisateur exige.
type Request struct {
	Tenant  string
	Regions []string // régions autorisées par la résidence des données
}

var ErrNoStamp = errors.New("stamps: aucun tampon conforme, en déployer un")

// Choose applique les règles dans l'ordre : dédié, résidence, capacité.
func Choose(catalog []Stamp, req Request) (Stamp, error) {
	var ok []Stamp
	for _, s := range catalog {
		if s.Dedicated == req.Tenant && s.Dedicated != "" {
			return s, nil // ① un tampon dédié l'emporte
		}
		if s.Dedicated == "" && slices.Contains(req.Regions, s.Region) &&
			s.Tenants < s.Max { // ② résidence puis capacité
			ok = append(ok, s)
		}
	}
	if len(ok) == 0 {
		return Stamp{}, ErrNoStamp
	}
	return slices.MinFunc(ok, func(a, b Stamp) int { // ③ le moins rempli
		return a.Tenants*b.Max - b.Tenants*a.Max
	}), nil
}

// Waves ordonne les tampons par anneau : le déploiement d'une version
// avance d'un anneau à l'autre, jamais sur tous à la fois.
func Waves(catalog []Stamp) [][]string {
	var out [][]string
	for _, s := range catalog {
		for len(out) <= s.Ring {
			out = append(out, nil)
		}
		out[s.Ring] = append(out[s.Ring], s.ID)
	}
	return out
}
