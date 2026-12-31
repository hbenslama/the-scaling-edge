package audit

import "testing"

// Corrigé de l'exercice de la fiche P090. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Anchor : ce qu'on publie à part, la longueur du journal et l'empreinte de sa tête.
type Anchor struct {
	Len  int
	Head string
}

func (l *Log) Anchor() Anchor { return Anchor{len(l.Entries), l.Head()} }

// Matches vérifie la chaîne, puis que l'entrée ancrée est toujours à sa place.
func (l *Log) Matches(a Anchor) bool {
	if l.Verify() != -1 || len(l.Entries) < a.Len {
		return false
	}
	return a.Len == 0 || l.Entries[a.Len-1].Hash == a.Head
}

func TestRemovedTailIsDetected(t *testing.T) {
	l := &Log{}
	for _, a := range []string{"login", "refund", "export"} {
		l.Append("agent-17", a)
	}
	a := l.Anchor()
	l.Append("agent-3", "login")
	if !l.Matches(a) {
		t.Fatal("un journal qui grandit reste conforme")
	}
	l.Entries = l.Entries[:2] // l'agent efface son export
	if l.Verify() != -1 {
		t.Fatal("la chaîne seule ne voit rien")
	}
	if l.Matches(a) {
		t.Fatal("la fin supprimée doit être détectée")
	}
	l.Append("agent-17", "logout") // puis comble le trou
	if l.Matches(a) {
		t.Fatal("l'entrée remplacée doit être détectée")
	}
}
