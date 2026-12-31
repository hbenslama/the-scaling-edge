package vertical

import (
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {
	s := New()
	s.Save(Hot{"e1", "Jazz", "2027-03-12", 800},
		Cold{strings.Repeat("d", 4000), strings.Repeat("p", 2000), "t&c"})
	if l := s.List(); len(l) != 1 || l[0].SeatsLeft != 800 {
		t.Fatal(l)
	}
	h, c, ok := s.Detail("e1")
	if !ok || h.Title != "Jazz" || len(c.Description) != 4000 {
		t.Fatal(h, ok)
	}
	hot, all := s.Bytes()
	if hot*100 > all {
		t.Fatalf("insufficient gain: %d / %d", hot, all)
	}
}
