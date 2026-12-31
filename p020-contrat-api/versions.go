// Package versioning implémente le pattern P020 Contrat d'API d'abord et
// versionnement du livre The Scaling Edge : le code ne produit que la
// dernière version ; des modules de changement la ramènent, pas à pas,
// vers la version que le client a figée. Code compagnon testé : go test
package versioning

import (
	"errors"
	"slices"
)

// Change : une rupture de compatibilité, datée, et sa traduction inverse.
type Change struct {
	Version string // date de la version qui introduit la rupture
	Note    string
	Down    func(body map[string]any) // nouvelle forme -> ancienne
}

var ErrUnknownVersion = errors.New("versioning: version inconnue")

// Render part de la réponse au format le plus récent et applique, du plus
// récent au plus ancien, chaque changement postérieur à pinned.
func Render(body map[string]any, pinned string, changes []Change,
	known []string) (map[string]any, error) {
	if !slices.Contains(known, pinned) { // ① version fermée et listée
		return nil, ErrUnknownVersion
	}
	out := clone(body)
	for i := len(changes) - 1; i >= 0; i-- { // ② à rebours
		if changes[i].Version > pinned { // dates AAAA-MM-JJ : ordre lexical
			changes[i].Down(out)
		}
	}
	return out, nil
}

func clone(m map[string]any) map[string]any {
	c := make(map[string]any, len(m))
	for k, v := range m {
		if sub, ok := v.(map[string]any); ok {
			v = clone(sub)
		}
		c[k] = v
	}
	return c
}
