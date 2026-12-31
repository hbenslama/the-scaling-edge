// Package lots implémente le pattern P130 Inférence par lots asynchrone
// du livre The Scaling Edge : les traitements massifs et non urgents
// partent en lots, hors des quotas temps réel, et seuls les éléments en
// échec sont repris.
// Code compagnon testé : go test -race ./...
package lots

import "fmt"

// Item : un élément à traiter, identifié pour être repris sans doublon.
type Item struct{ ID, Input string }

// Split découpe en lots d'au plus size éléments.
func Split(items []Item, size int) [][]Item {
	var out [][]Item
	for i := 0; i < len(items); i += size {
		out = append(out, items[i:min(i+size, len(items))])
	}
	return out
}

// Submit envoie un lot et rend, plus tard, les résultats et les échecs.
type Submit func(batch []Item) (done map[string]string, failed []Item)

// Process traite tout, reprend les échecs au plus retries fois.
func Process(items []Item, size, retries int, submit Submit,
	log func(string)) (map[string]string, []Item) {
	results := map[string]string{}
	todo := items
	for round := 0; round <= retries && len(todo) > 0; round++ {
		var failed []Item
		for i, b := range Split(todo, size) { // ① lots bornés
			done, f := submit(b)
			for id, out := range done {
				results[id] = out // ② par identifiant : pas de doublon
			}
			failed = append(failed, f...)
			log(fmt.Sprintf("passe %d, lot %d : %d traités, %d échecs",
				round+1, i+1, len(done), len(f)))
		}
		todo = failed // ③ on ne reprend que les échecs
	}
	return results, todo
}
