// Package timeout implements the P061 Timeout pattern from the book The
// Scaling Edge: each outgoing call has a maximum duration, taken from the
// time budget left to the incoming request.
// Tested companion code: go test -race ./...
package timeout

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrTimeout = errors.New("deadline exceeded")

// Budget returns the time granted to a call: its own limit, but never
// more than what the incoming request has left, minus a margin.
func Budget(ctx context.Context, limit, margin time.Duration) time.Duration {
	dl, ok := ctx.Deadline()
	if !ok {
		return limit
	}
	left := time.Until(dl) - margin // ① keep enough time to answer
	return max(0, min(limit, left))
}

// Call runs fn with a timeout; fn must honor ctx.
func Call(ctx context.Context, name string, limit time.Duration,
	fn func(context.Context) (string, error)) (string, error) {
	b := Budget(ctx, limit, 20*time.Millisecond)
	if b == 0 {
		return "", fmt.Errorf("%s: %w", name, ErrTimeout) // ② too late
	}
	ctx, cancel := context.WithTimeout(ctx, b)
	defer cancel() // ③ frees the timer, even on success
	v, err := fn(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return "", fmt.Errorf("%s: %w", name, ErrTimeout)
	}
	return v, err
}
