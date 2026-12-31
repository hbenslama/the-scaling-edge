// Package synthetic implements the P116 Synthetic Monitoring pattern
// from the book The Scaling Edge: a fake customer goes through the site
// from several regions, every minute, and the team knows before the real
// customers do.
// Tested companion code: go test -race ./...
package synthetic

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Step: one step of the journey, with what is expected from it.
type Step struct {
	Path, Want string
	Max        time.Duration
}

// Probe plays the journey; it stops at the first failing step.
func Probe(c *http.Client, base string, steps []Step) error {
	for _, s := range steps {
		start := time.Now()
		resp, err := c.Get(base + s.Path)
		if err != nil {
			return fmt.Errorf("%s: %w", s.Path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		switch {
		case resp.StatusCode != http.StatusOK:
			return fmt.Errorf("%s: status %d", s.Path, resp.StatusCode)
		case !strings.Contains(string(body), s.Want): // ① the content
			return fmt.Errorf("%s: %q missing", s.Path, s.Want)
		case time.Since(start) > s.Max: // ② slowness is an outage
			return fmt.Errorf("%s: too slow", s.Path)
		}
	}
	return nil
}

// Decide alerts only if enough regions see the failure.
func Decide(byRegion map[string]error, quorum int) string {
	failed := 0
	for _, err := range byRegion {
		if err != nil {
			failed++
		}
	}
	if failed >= quorum { // ③ a lone probe can be wrong
		return fmt.Sprintf("alert: %d regions out of %d failing",
			failed, len(byRegion))
	}
	return fmt.Sprintf("ok: %d region(s) failing, below quorum",
		failed)
}
