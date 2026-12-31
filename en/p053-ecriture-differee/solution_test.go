package behind

import (
	"context"
	"testing"
	"time"
)

// Solution to the exercise of entry P053. Statement and explanation:
// solutions/, at the root of the repository.

// Run flushes the buffer on every tick, then one last time on shutdown.
func (c *Counter) Run(ctx context.Context, tick <-chan time.Time) error {
	for {
		select {
		case <-tick:
			c.Flush() // a failure keeps the batch: the next tick retries
		case <-ctx.Done():
			return c.Flush() // the HTTP server has already stopped: nobody writes anymore
		}
	}
}

func TestNothingIsLostOnShutdown(t *testing.T) {
	total, writes := 0, 0
	c := New(1000, func(b map[string]int) error {
		writes++
		for _, n := range b {
			total += n
		}
		return nil
	})
	ctx, stop := context.WithCancel(context.Background())
	tick, done := make(chan time.Time), make(chan error)
	go func() { done <- c.Run(ctx, tick) }()
	c.Add("e1", 3)
	tick <- time.Now()
	tick <- time.Now() // received after the first flush ended
	c.Add("e2", 4)
	stop()
	if err := <-done; err != nil || total != 7 || writes != 2 {
		t.Fatalf("%v, total %d, %d writes", err, total, writes)
	}
}
