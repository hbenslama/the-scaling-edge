// Package dlq implements the P029 Dead Letter Queue pattern from the book
// The Scaling Edge: a message that fails too often, or that can never
// succeed, leaves the main queue with its diagnosis.
// Tested companion code: go test -race ./...
package dlq

import (
	"errors"
	"time"
)

// Permanent marks an error that no retry will fix.
type Permanent struct{ Err error }

func (p Permanent) Error() string { return "permanent: " + p.Err.Error() }
func (p Permanent) Unwrap() error { return p.Err }

// Outcome: what the consumer does with the message.
type Outcome int

const (
	Done       Outcome = iota // acknowledge
	Retry                     // let the queue redeliver it later
	DeadLetter                // move to the dead letter queue
)

// Dead: what is kept to understand and replay.
type Dead struct {
	ID       string
	Body     []byte
	Attempts int
	Reason   string
	At       time.Time
}

// Decide applies the policy: permanent error or too many attempts.
func Decide(err error, attempts, max int) Outcome {
	switch {
	case err == nil:
		return Done
	case errors.As(err, new(Permanent)): // ① no point insisting
		return DeadLetter
	case attempts >= max: // ② poison message
		return DeadLetter
	default:
		return Retry // ③ transient error: retry later
	}
}

// Backoff: delay before the next attempt, doubled each time.
func Backoff(attempts int, base, max time.Duration) time.Duration {
	d := base << (attempts - 1)
	if d > max || d <= 0 {
		return max
	}
	return d
}
