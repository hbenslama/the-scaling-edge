// Package onboarding implements the P098 Automated Tenant Onboarding
// pattern from the book The Scaling Edge: the creation of a customer is a
// sequence of idempotent, recorded steps that can be restarted after a
// failure without redoing anything.
// Tested companion code: go test -race ./...
package onboarding

import "fmt"

type Step struct {
	Name string
	Do   func(tenant string) error // idempotent
}

// Journal: the progress, stored with the customer.
type Journal map[string]bool

// Run executes the steps not yet done, in order.
func Run(tenant string, steps []Step, j Journal) error {
	for _, s := range steps {
		if j[s.Name] {
			continue // ① already done: do not start again
		}
		if err := s.Do(tenant); err != nil {
			// ② stop here, the journal says where to resume
			return fmt.Errorf("%s: step %q: %w", tenant, s.Name, err)
		}
		j[s.Name] = true // ③ recorded only after success
	}
	return nil
}
