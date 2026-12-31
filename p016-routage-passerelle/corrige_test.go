package routing

import (
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P016. Énoncé et explication :
// corriges/, à la racine du dépôt.

// hasPathPrefix n'accepte qu'un segment entier : /api/orders ou /api/orders/...
func hasPathPrefix(path, prefix string) bool {
	rest, ok := strings.CutPrefix(path, strings.TrimSuffix(prefix, "/"))
	return ok && (rest == "" || rest[0] == '/')
}

func TestPrefixStopsAtASlash(t *testing.T) {
	for path, want := range map[string]bool{
		"/api/orders": true, "/api/orders/": true, "/api/orders/42": true,
		"/api/ordersX": false, "/api/orders-export": false, "/api": false,
	} {
		if got := hasPathPrefix(path, "/api/orders"); got != want {
			t.Errorf("%s: %v", path, got)
		}
	}
	if !hasPathPrefix("/anything", "/") {
		t.Error("la racine doit tout capturer")
	}
}
