// Package saga implements the P037 Orchestrated Saga pattern from the book
// The Scaling Edge: an orchestrator chains the steps of a business
// operation and, on failure, runs the compensations in reverse.
// Tested companion code: go test -race ./...
package saga

import (
	"context"
	"errors"
	"fmt"
)

// Step: an action local to one service and its inverse.
type Step struct {
	Name string
	Do   func(ctx context.Context) error
	Undo func(ctx context.Context) error // compensation, idempotent
}

// Log: what the orchestrator writes at each step (in a database in production).
type Log func(step, state string)

var ErrCompensationFailed = errors.New("saga: compensation failed")

// Run executes the steps; on the first failure, compensates what is done.
func Run(ctx context.Context, steps []Step, log Log) error {
	for i, s := range steps {
		log(s.Name, "start")
		if err := s.Do(ctx); err != nil {
			log(s.Name, "failed")
			return compensate(ctx, steps[:i], log, // ① in reverse
				fmt.Errorf("saga: %s: %w", s.Name, err))
		}
		log(s.Name, "done") // ② state survives a restart
	}
	return nil
}

func compensate(ctx context.Context, done []Step, log Log,
	cause error) error {
	for i := len(done) - 1; i >= 0; i-- {
		s := done[i]
		if s.Undo == nil {
			continue // step with no effect to undo
		}
		if err := s.Undo(ctx); err != nil { // ③ retry it, never ignore it
			log(s.Name, "compensation failed")
			return errors.Join(cause, ErrCompensationFailed, err)
		}
		log(s.Name, "compensated")
	}
	return cause
}
