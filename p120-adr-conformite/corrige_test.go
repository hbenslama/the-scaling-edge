package conformite

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P120. Énoncé et explication :
// corriges/, à la racine du dépôt.

// ADR-014 : une image de service pèse 150 Mo au plus. Dérogation nominative seulement.
const maxImageMB = 150

func CheckImages(sizesMB map[string]int, waivers map[string]int) []string {
	var out []string
	for name, mb := range sizesMB {
		limit := max(maxImageMB, waivers[name])
		if mb > limit {
			out = append(out, fmt.Sprintf("%s: %d Mo > %d (ADR-014)", name, mb, limit))
		}
	}
	sort.Strings(out)
	return out
}

func TestImageSizes(t *testing.T) {
	// En CI, les tailles viennent de « docker image inspect -f '{{.Size}}' ».
	sizes := map[string]int{"api": 38, "web": 151, "pdf": 420}
	got := CheckImages(sizes, map[string]int{"pdf": 450})
	if len(got) != 1 || !strings.HasPrefix(got[0], "web") {
		t.Fatalf("%q", got)
	}
}
