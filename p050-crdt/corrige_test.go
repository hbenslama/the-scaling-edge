package crdt

import (
	"fmt"
	"maps"
	"testing"
)

// Corrigé de l'exercice de la fiche P050. Énoncé et explication :
// corriges/, à la racine du dépôt.

// ORSet : chaque ajout porte une étiquette unique ; on ne retire que les étiquettes vues.
type ORSet struct {
	node    string
	seq     int
	added   map[string]string // étiquette -> élément
	removed map[string]bool   // étiquettes retirées
}

func NewORSet(node string) *ORSet {
	return &ORSet{node: node, added: map[string]string{}, removed: map[string]bool{}}
}

func (s *ORSet) Add(v string) {
	s.seq++
	s.added[fmt.Sprintf("%s-%d", s.node, s.seq)] = v
}

func (s *ORSet) Remove(v string) {
	for tag, x := range s.added {
		if x == v {
			s.removed[tag] = true
		}
	}
}

func (s *ORSet) Has(v string) bool {
	for tag, x := range s.added {
		if x == v && !s.removed[tag] {
			return true
		}
	}
	return false
}

func (s *ORSet) Merge(o *ORSet) {
	maps.Copy(s.added, o.added)
	maps.Copy(s.removed, o.removed)
}

func TestConcurrentAddSurvivesRemove(t *testing.T) {
	paris, montreal := NewORSet("paris"), NewORSet("montreal")
	paris.Add("show-42")
	montreal.Merge(paris)
	montreal.Remove("show-42") // Montréal retire ce qu'il a vu
	paris.Add("show-42")       // Paris ajoute au même moment
	paris.Merge(montreal)
	montreal.Merge(paris)
	montreal.Merge(paris) // fusion rejouée
	if !paris.Has("show-42") || !montreal.Has("show-42") {
		t.Fatal("l'ajout concurrent doit survivre")
	}
	paris.Remove("show-42")
	montreal.Merge(paris)
	if montreal.Has("show-42") {
		t.Fatal("toutes les étiquettes ont été vues : l'élément disparaît")
	}
}
