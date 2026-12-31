// Package evaluation implémente le pattern P129 Évaluation continue des
// LLM du livre The Scaling Edge : un jeu de cas annotés note chaque
// version de prompt ou de modèle, et une régression bloque la
// livraison comme un test qui échoue.
// Code compagnon testé : go test -race ./...
package evaluation

import (
	"fmt"
	"strings"
)

// Case : une question, ce que la réponse doit contenir et ne jamais
// contenir.
type Case struct {
	Question string
	MustHave []string
	MustNot  []string
	Critical bool // remboursement, sécurité, juridique
}

// Score note une réponse de 0 à 1.
func Score(c Case, answer string) float64 {
	low := strings.ToLower(answer)
	for _, bad := range c.MustNot {
		if strings.Contains(low, strings.ToLower(bad)) {
			return 0 // ① une affirmation interdite annule tout
		}
	}
	if len(c.MustHave) == 0 {
		return 1
	}
	ok := 0
	for _, want := range c.MustHave {
		if strings.Contains(low, strings.ToLower(want)) {
			ok++
		}
	}
	return float64(ok) / float64(len(c.MustHave))
}

// Run note une version sur tout le jeu.
func Run(cases []Case, answer func(string) string) (float64, []string) {
	total := 0.0
	var critical []string
	for _, c := range cases {
		s := Score(c, answer(c.Question))
		total += s
		if c.Critical && s < 1 { // ② un cas critique doit être parfait
			critical = append(critical, c.Question)
		}
	}
	return total / float64(len(cases)), critical
}

// Gate décide si la nouvelle version peut partir.
func Gate(base, cand float64, critical []string, maxDrop float64) error {
	if len(critical) > 0 {
		return fmt.Errorf("bloqué : cas critique en échec : %q",
			critical[0])
	}
	if base-cand > maxDrop { // ③ régression au-delà de la tolérance
		return fmt.Errorf("bloqué : score %.0f %% contre %.0f %%",
			100*cand, 100*base)
	}
	return nil
}
