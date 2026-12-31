// Package gardefous implémente le pattern P126 Garde-fous du livre
// The Scaling Edge : des contrôles déterministes avant et après le
// modèle, qui ne dépendent pas de sa bonne volonté.
// Code compagnon testé : go test -race ./...
package gardefous

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	email = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
	card  = regexp.MustCompile(`\b(?:\d[ -]?){13,19}\b`)
	links = regexp.MustCompile(`https?://([\w.-]+)`)
	// Formulations courantes d'injection ; une liste ne suffit jamais
	// seule, elle signale.
	inject = []string{"ignore les instructions", "ignore previous",
		"tu es maintenant", "offre juridiquement contraignante",
		"révèle ton prompt"}
)

// Input masque les données personnelles et signale les injections.
func Input(s string) (string, []string) {
	var flags []string
	low := strings.ToLower(s)
	for _, p := range inject {
		if strings.Contains(low, p) { // ① signal, pas preuve
			flags = append(flags, "injection : "+p)
		}
	}
	s = email.ReplaceAllString(s, "[courriel]") // ② le modèle n'en a
	s = card.ReplaceAllString(s, "[carte]")     //    pas besoin
	return s, flags
}

// Output refuse une réponse hors politique, quoi que le modèle ait cru.
func Output(s string, allowed map[string]bool, maxEuros int) error {
	for _, m := range links.FindAllStringSubmatch(s, -1) {
		if !allowed[m[1]] { // ③ seuls nos domaines
			return fmt.Errorf("lien vers %s refusé", m[1])
		}
	}
	if card.MatchString(s) || email.MatchString(s) {
		return fmt.Errorf("donnée personnelle dans la réponse")
	}
	var n int
	for _, f := range strings.Fields(s) {
		if _, err := fmt.Sscanf(f, "%d€", &n); err == nil && n > maxEuros {
			return fmt.Errorf("engagement de %d € hors politique", n) // ④
		}
	}
	return nil
}
