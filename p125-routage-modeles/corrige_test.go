package routage

import (
	"fmt"
	"testing"
)

// Corrigé de l'exercice de la fiche P125. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Fit garde dans la chaîne les modèles dont la fenêtre contient le prompt et la réponse.
func Fit(route Route, window map[string]int, promptTokens, answerTokens int) (Route, error) {
	out := Route{Kind: route.Kind}
	for _, m := range route.Chain {
		if window[m.Name] >= promptTokens+answerTokens {
			out.Chain = append(out.Chain, m)
		}
	}
	if len(out.Chain) == 0 {
		return out, fmt.Errorf("%s: %d jetons, aucun modèle assez grand", route.Kind, promptTokens)
	}
	return out, nil
}

func TestLongPromptSkipsSmallModels(t *testing.T) {
	route := Route{Kind: "summarize", Chain: []Model{{Name: "small"}, {Name: "large"}}}
	window := map[string]int{"small": 8_000, "large": 200_000}
	for _, c := range []struct {
		tokens int
		first  string
	}{{2_000, "small"}, {7_500, "large"}, {150_000, "large"}, {500_000, ""}} {
		r, err := Fit(route, window, c.tokens, 1_000)
		if c.first == "" {
			if err == nil {
				t.Errorf("%d: refus attendu, pas de troncature silencieuse", c.tokens)
			}
			continue
		}
		if err != nil || r.Chain[0].Name != c.first {
			t.Errorf("%d: %+v %v", c.tokens, r, err)
		}
	}
}
