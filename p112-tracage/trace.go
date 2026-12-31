// Package tracage implémente le pattern P112 Traçage distribué du
// livre The Scaling Edge : chaque appel forme un segment rattaché à
// une trace commune, propagée par l'en-tête W3C traceparent ; on lit
// ensuite le chemin critique.
// Code compagnon testé : go test -race ./...
package tracage

import (
	"fmt"
	"strings"
	"time"
)

// Traceparent formate l'en-tête W3C : version, trace, parent, drapeaux.
func Traceparent(traceID, spanID string, sampled bool) string {
	flags := "00"
	if sampled {
		flags = "01"
	}
	return fmt.Sprintf("00-%s-%s-%s", traceID, spanID, flags) // ①
}

// Parse relit l'en-tête reçu par le service suivant.
func Parse(h string) (traceID, parentID string, err error) {
	p := strings.Split(h, "-")
	if len(p) != 4 || len(p[1]) != 32 || len(p[2]) != 16 {
		return "", "", fmt.Errorf("traceparent invalide : %q", h)
	}
	return p[1], p[2], nil
}

// Span : un segment de la trace.
type Span struct {
	ID, Parent, Name string
	Start, End       time.Duration // depuis le début de la trace
}

// Critical descend de la racine vers l'enfant le plus long, à chaque
// niveau : c'est là que le temps passe.
func Critical(spans []Span, root string) []string {
	var path []string
	for cur := root; cur != ""; {
		var next Span
		for _, s := range spans {
			if s.ID == cur {
				path = append(path, fmt.Sprintf("%s %d ms", s.Name,
					(s.End-s.Start).Milliseconds()))
			}
			if s.Parent == cur && s.End-s.Start > next.End-next.Start {
				next = s // ② l'enfant le plus long
			}
		}
		cur = next.ID
	}
	return path
}
