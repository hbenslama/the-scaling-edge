// Package synthetique implémente le pattern P116 Surveillance
// synthétique du livre The Scaling Edge : un faux client parcourt le
// site depuis plusieurs régions, toutes les minutes, et l'équipe sait
// avant les vrais clients.
// Code compagnon testé : go test -race ./...
package synthetique

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Step : une étape du parcours, avec ce qu'on attend d'elle.
type Step struct {
	Path, Want string
	Max        time.Duration
}

// Probe joue le parcours ; il s'arrête à la première étape en échec.
func Probe(c *http.Client, base string, steps []Step) error {
	for _, s := range steps {
		start := time.Now()
		resp, err := c.Get(base + s.Path)
		if err != nil {
			return fmt.Errorf("%s : %w", s.Path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		switch {
		case resp.StatusCode != http.StatusOK:
			return fmt.Errorf("%s : statut %d", s.Path, resp.StatusCode)
		case !strings.Contains(string(body), s.Want): // ① le contenu
			return fmt.Errorf("%s : %q absent", s.Path, s.Want)
		case time.Since(start) > s.Max: // ② la lenteur est une panne
			return fmt.Errorf("%s : trop lent", s.Path)
		}
	}
	return nil
}

// Decide n'alerte que si assez de régions voient l'échec.
func Decide(byRegion map[string]error, quorum int) string {
	failed := 0
	for _, err := range byRegion {
		if err != nil {
			failed++
		}
	}
	if failed >= quorum { // ③ une sonde isolée peut se tromper
		return fmt.Sprintf("alerte : %d régions sur %d en échec",
			failed, len(byRegion))
	}
	return fmt.Sprintf("ok : %d région(s) en échec, sous le quorum",
		failed)
}
