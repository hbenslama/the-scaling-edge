// Package guardrails implements the P126 Guardrails pattern from the book
// The Scaling Edge: deterministic checks before and after the model, which
// do not depend on its goodwill.
// Tested companion code: go test -race ./...
package guardrails

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	email = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
	card  = regexp.MustCompile(`\b(?:\d[ -]?){13,19}\b`)
	links = regexp.MustCompile(`https?://([\w.-]+)`)
	// Common injection phrasings; a list is never enough on
	// its own, it flags.
	inject = []string{"ignore the instructions", "ignore previous",
		"you are now", "legally binding offer",
		"reveal your prompt"}
)

// Input masks personal data and flags injections.
func Input(s string) (string, []string) {
	var flags []string
	low := strings.ToLower(s)
	for _, p := range inject {
		if strings.Contains(low, p) { // ① a signal, not proof
			flags = append(flags, "injection: "+p)
		}
	}
	s = email.ReplaceAllString(s, "[email]") // ② the model does not
	s = card.ReplaceAllString(s, "[card]")   //    need them
	return s, flags
}

// Output rejects an answer outside policy, whatever the model believed.
func Output(s string, allowed map[string]bool, maxEuros int) error {
	for _, m := range links.FindAllStringSubmatch(s, -1) {
		if !allowed[m[1]] { // ③ only our domains
			return fmt.Errorf("link to %s rejected", m[1])
		}
	}
	if card.MatchString(s) || email.MatchString(s) {
		return fmt.Errorf("personal data in the answer")
	}
	var n int
	for _, f := range strings.Fields(s) {
		amount, ok := strings.CutPrefix(f, "€")
		if !ok {
			continue
		}
		_, err := fmt.Sscanf(amount, "%d", &n)
		if err == nil && n > maxEuros {
			return fmt.Errorf("commitment of €%d outside policy", n) // ④
		}
	}
	return nil
}
