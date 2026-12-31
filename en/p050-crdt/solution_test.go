package crdt

import (
	"fmt"
	"maps"
	"testing"
)

// Solution to the exercise of entry P050. Statement and explanation:
// solutions/, at the root of the repository.

// ORSet : every add carries a unique tag; only the tags seen are removed.
type ORSet struct {
	node    string
	seq     int
	added   map[string]string // tag -> element
	removed map[string]bool   // removed tags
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
	montreal.Remove("show-42") // Montreal removes what it saw
	paris.Add("show-42")       // Paris adds at the same time
	paris.Merge(montreal)
	montreal.Merge(paris)
	montreal.Merge(paris) // merge replayed
	if !paris.Has("show-42") || !montreal.Has("show-42") {
		t.Fatal("the concurrent add must survive")
	}
	paris.Remove("show-42")
	montreal.Merge(paris)
	if montreal.Has("show-42") {
		t.Fatal("every tag was seen: the element disappears")
	}
}
