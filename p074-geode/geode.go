// Package geode implémente le pattern P074 Géode du livre The Scaling
// Edge : chaque région déploie toute l'application et lit des données
// répliquées partout ; la requête va à la géode saine la plus proche.
// Code compagnon testé : go test -race ./...
package geode

import "time"

// Geode : un déploiement complet dans une région.
type Geode struct {
	Region  string
	Healthy bool
	RTT     time.Duration // mesuré depuis le client, par la bordure
}

// Pick choisit la géode saine la plus proche ; toutes savent tout servir.
func Pick(gs []Geode) (string, bool) {
	best, found := Geode{}, false
	for _, g := range gs {
		if !g.Healthy {
			continue // ① une géode en panne est simplement ignorée
		}
		if !found || g.RTT < best.RTT {
			best, found = g, true // ② la plus proche gagne
		}
	}
	return best.Region, found // ③ toute géode sert tout le monde
}
