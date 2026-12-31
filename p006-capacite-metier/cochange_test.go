package cochange

import (
	"math"
	"strings"
	"testing"
)

func mod(f string) string {
	if !strings.HasPrefix(f, "modules/") {
		return ""
	}
	return strings.Split(f, "/")[1]
}

func TestCouplings(t *testing.T) {
	commits := [][]string{
		{"modules/pricing/a.go", "modules/ticketing/b.go"},
		{"modules/pricing/c.go", "modules/ticketing/d.go", "README.md"},
		{"modules/pricing/e.go"},
		{"modules/catalog/f.go", "modules/catalog/g.go"},
		{"modules/catalog/h.go", "modules/ticketing/i.go"},
	}
	got := Couplings(commits, mod, 0)
	if len(got) != 2 {
		t.Fatalf("paires = %+v", got)
	}
	p := got[0]
	if p.A != "pricing" || p.B != "ticketing" || p.Shared != 2 {
		t.Fatalf("première paire = %+v", p)
	}
	// pricing : 3 commits, ticketing : 3 commits, ensemble : 2 → 2/4
	if math.Abs(p.Ratio-0.5) > 1e-9 {
		t.Fatalf("ratio = %v", p.Ratio)
	}
	if len(Couplings(commits, mod, 0.4)) != 1 {
		t.Fatal("le seuil doit filtrer catalog/ticketing (0,25)")
	}
}

func TestEmptyHistory(t *testing.T) {
	if got := Couplings(nil, mod, 0); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}
