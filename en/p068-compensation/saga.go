// Package compensation implements the P068 Compensating Transaction
// pattern from the book The Scaling Edge: each step committed in another
// system has its inverse action, replayed in reverse order.
// Tested companion code: go test -race ./...
package compensation

import "fmt"

type Step struct {
	Name string
	Do   func() error
	Undo func() error // must be idempotent: it can be replayed
}

// Run executes the steps; on failure, compensates those already done.
func Run(steps []Step) error {
	for i, s := range steps {
		if err := s.Do(); err != nil {
			for j := i - 1; j >= 0; j-- { // ① newest first
				if uerr := steps[j].Undo(); uerr != nil {
					// ② a failed compensation goes to recovery
					return fmt.Errorf("%s: %w; compensation %s to "+
						"resume: %v", s.Name, err, steps[j].Name, uerr)
				}
			}
			return fmt.Errorf("%s: %w, steps compensated", s.Name, err)
		}
	}
	return nil // ③ no step is undone: everything is committed
}
