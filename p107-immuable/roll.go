// Package immuable implémente le pattern P107 Infrastructure immuable
// du livre The Scaling Edge : on ne modifie jamais un serveur en place ;
// on construit une nouvelle image et on remplace les instances.
// Code compagnon testé : go test -race ./...
package immuable

import "fmt"

// Instance : une machine lancée depuis une image ; Sum est l'empreinte
// de son disque système, mesurée au démarrage puis périodiquement.
type Instance struct {
	Name, Image, Sum string
}

// Drift signale les instances modifiées depuis leur lancement.
func Drift(fleet []Instance, golden map[string]string) []string {
	var out []string
	for _, in := range fleet {
		if in.Sum != golden[in.Image] { // ① quelqu'un a modifié en place
			out = append(out, in.Name)
		}
	}
	return out
}

// Roll remplace la flotte par lots : lancer le neuf, puis retirer
// l'ancien.
func Roll(fleet []Instance, image string, batch int) []string {
	var steps []string
	for i := 0; i < len(fleet); i += batch {
		end := min(i+batch, len(fleet))
		for _, old := range fleet[i:end] {
			steps = append(steps, fmt.Sprintf("lancer %s-%s depuis %s",
				old.Name, image, image)) // ② du neuf, pas de mise à jour
		}
		steps = append(steps, "attendre les sondes de santé") // ③
		for _, old := range fleet[i:end] {
			steps = append(steps, "retirer "+old.Name)
		}
	}
	return steps
}
