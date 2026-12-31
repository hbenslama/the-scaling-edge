// Package workers implements the P023 Competing Consumers pattern from the
// book The Scaling Edge: several consumers drain the same queue, and
// Little's law says how many are needed.
// Tested companion code: go test -race ./...
package workers

import (
	"context"
	"math"
	"sync"
	"time"
)

// Needed: consumers required to keep up with an arrival rate,
// with headroom (0.7 = each consumer busy 70% of the time).
func Needed(perSecond float64, service time.Duration, target float64) int {
	busy := perSecond * service.Seconds() // ① Little's law: L = λ × W
	return int(math.Ceil(busy / target))
}

// Run starts n consumers that share the messages from next.
// next returns false when the queue is empty for good.
func Run(ctx context.Context, n int, next func() (string, bool),
	handle func(context.Context, string) error,
	ack func(string)) {
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				id, ok := next() // ② each takes the next available
				if !ok {
					return
				}
				if handle(ctx, id) == nil {
					ack(id) // ③ otherwise the queue redelivers
				}
			}
		}()
	}
	wg.Wait()
}
