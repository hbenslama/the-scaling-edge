// Package level implements the P024 Queue-Based Load Leveling pattern from
// the book The Scaling Edge: the queue absorbs the peak, a consumer drains
// it at the rate the fragile resource can bear, and a waiting room does
// the same for people.
// Tested companion code: go test -race ./...
package level

import (
	"context"
	"sync"
	"time"
)

// Drain empties in at one item per interval, whatever the arrival
// rate: the resource never sees the spike.
func Drain(ctx context.Context, in <-chan string, interval time.Duration,
	process func(string)) {
	tick := time.NewTicker(interval) // ① the output rate is fixed
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			select {
			case job, ok := <-in: // ② at most one item per tick
				if !ok {
					return
				}
				process(job)
			default: // empty queue: wait for the next tick
			}
		}
	}
}

// Room: a numbered waiting room, like at the counter.
type Room struct {
	mu      sync.Mutex
	next    int // next number handed out
	serving int // numbers <= serving may enter
}

// Join gives a number; it no longer changes, even if the client reloads.
func (r *Room) Join() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	return r.next
}

// Advance lets n more people in, based on measured capacity.
func (r *Room) Advance(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.serving = min(r.serving+n, r.next) // ③ never more than the queue
}

// Ahead returns the number of people ahead; 0: it is your turn.
func (r *Room) Ahead(ticket int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return max(0, ticket-r.serving)
}
