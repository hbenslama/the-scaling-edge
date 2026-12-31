// Package runbooks implémente le pattern P117 Runbooks et remédiation
// automatisée du livre The Scaling Edge : le diagnostic et le geste
// connus sont écrits en code, bornés, journalisés, et l'humain reprend
// la main dès que le cas sort du connu.
// Code compagnon testé : go test -race ./...
package runbooks

import (
	"fmt"
	"time"
)

// Runbook : un diagnostic, un geste, et ses garde-fous.
type Runbook struct {
	Name     string
	Diagnose func() (bool, string) // le cas est-il bien celui prévu ?
	Fix      func() error
	Cooldown time.Duration // pas deux gestes rapprochés
	last     time.Time
}

// Run renvoie ce qui a été fait, pour l'incident et le compte rendu.
func (rb *Runbook) Run(now time.Time) string {
	ok, why := rb.Diagnose()
	if !ok { // ① hors du cas prévu : on n'improvise pas
		return rb.Name + " : diagnostic négatif (" + why + "), escalade"
	}
	if !rb.last.IsZero() && now.Sub(rb.last) < rb.Cooldown { // ②
		return rb.Name + " : déjà appliqué il y a " +
			now.Sub(rb.last).String() + ", escalade"
	}
	rb.last = now
	if err := rb.Fix(); err != nil { // ③ l'échec du geste escalade aussi
		return fmt.Sprintf("%s : échec (%v), escalade", rb.Name, err)
	}
	return rb.Name + " : " + why + ", corrigé"
}
