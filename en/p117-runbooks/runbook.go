// Package runbooks implements the P117 Runbooks and Automated Remediation
// pattern from the book The Scaling Edge: the known diagnosis and action
// are written in code, bounded, logged, and a human takes over as soon as
// the case is not a known one.
// Tested companion code: go test -race ./...
package runbooks

import (
	"fmt"
	"time"
)

// Runbook: a diagnosis, a fix, and its safeguards.
type Runbook struct {
	Name     string
	Diagnose func() (bool, string) // is this really the expected case?
	Fix      func() error
	Cooldown time.Duration // no two fixes close together
	last     time.Time
}

// Run returns what was done, for the incident and the postmortem.
func (rb *Runbook) Run(now time.Time) string {
	ok, why := rb.Diagnose()
	if !ok { // ① not the expected case: no improvising
		return rb.Name + ": diagnosis negative (" + why + "), escalate"
	}
	if !rb.last.IsZero() && now.Sub(rb.last) < rb.Cooldown { // ②
		return rb.Name + ": already applied " +
			now.Sub(rb.last).String() + " ago, escalate"
	}
	rb.last = now
	if err := rb.Fix(); err != nil { // ③ a failed fix escalates too
		return fmt.Sprintf("%s: failed (%v), escalate", rb.Name, err)
	}
	return rb.Name + ": " + why + ", fixed"
}
