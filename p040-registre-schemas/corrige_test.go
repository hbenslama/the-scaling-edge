package schema

import "testing"

// Corrigé de l'exercice de la fiche P040. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Forward : les lecteurs restés à l'ancien schéma lisent les nouveaux messages.
// C'est la vérification « arrière » avec les rôles échangés.
func Forward(old, next Schema) error { return Backward(next, old) }

func TestForward(t *testing.T) {
	old := Schema{"id": {Type: "string"}, "note": {Type: "string", HasDefault: true}}
	cases := []struct {
		name string
		next Schema
		ok   bool
	}{
		{"champ ajouté, même sans défaut", Schema{"id": {Type: "string"}, "note": {Type: "string"}, "seat": {Type: "string"}}, true},
		{"champ à défaut retiré", Schema{"id": {Type: "string"}}, true},
		{"champ obligatoire retiré", Schema{"note": {Type: "string"}}, false},
		{"type changé", Schema{"id": {Type: "int"}, "note": {Type: "string"}}, false},
	}
	for _, c := range cases {
		if err := Forward(old, c.next); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
