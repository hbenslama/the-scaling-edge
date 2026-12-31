// Package behind implements the P053 Write-Behind pattern from the book
// The Scaling Edge: concert page views are counted in memory, then written
// to the database in batches.
// Tested companion code: go test -race ./...
package behind

import "sync"

// Flusher writes a batch in a single query (INSERT ... ON CONFLICT).
type Flusher func(batch map[string]int) error

type Counter struct {
	mu      sync.Mutex
	pending map[string]int
	max     int
	flush   Flusher
}

func New(max int, f Flusher) *Counter {
	return &Counter{pending: map[string]int{}, max: max, flush: f}
}

// Add does not touch the database: it accumulates in memory.
func (c *Counter) Add(key string, n int) error {
	c.mu.Lock()
	c.pending[key] += n // ① 10,000 views become one row
	full := len(c.pending) >= c.max
	c.mu.Unlock()
	if full {
		return c.Flush() // ② batch full: write right away
	}
	return nil
}

// Flush is also called by a timer, and when the service stops.
func (c *Counter) Flush() error {
	c.mu.Lock()
	batch := c.pending
	c.pending = map[string]int{}
	c.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	if err := c.flush(batch); err != nil {
		c.mu.Lock()
		for k, n := range batch { // ③ failure: the batch goes back to pending
			c.pending[k] += n
		}
		c.mu.Unlock()
		return err
	}
	return nil
}
