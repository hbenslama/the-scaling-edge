// Package routing implémente le pattern P016 Routage par passerelle du
// livre The Scaling Edge : une table de règles envoie chaque requête au
// bon service, et à la bonne version, sans que le client le sache.
// Code compagnon testé : go test -race ./...
package routing

import (
	"net/http"
	"strings"
)

// Rule : conditions sur la requête, et le service qui la reçoit.
type Rule struct {
	Host   string // vide : tous les hôtes
	Prefix string
	Header string // facultatif : en-tête à tester...
	Value  string // ... et sa valeur attendue
	Strip  bool   // retirer le préfixe avant de transmettre
	Target http.Handler
}

// Router applique la première règle qui correspond, dans l'ordre.
type Router []Rule

func (rt Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for _, rule := range rt { // ① l'ordre de la table est la priorité
		if rule.Host != "" && rule.Host != r.Host {
			continue
		}
		if !strings.HasPrefix(r.URL.Path, rule.Prefix) {
			continue
		}
		if rule.Header != "" && r.Header.Get(rule.Header) != rule.Value {
			continue // ② version choisie par en-tête
		}
		if rule.Strip { // ③ le service ignore le chemin public
			r = r.Clone(r.Context())
			r.URL.Path = "/" + strings.TrimPrefix(
				strings.TrimPrefix(r.URL.Path, rule.Prefix), "/")
		}
		rule.Target.ServeHTTP(w, r)
		return
	}
	http.NotFound(w, r) // ④ rien d'implicite
}
