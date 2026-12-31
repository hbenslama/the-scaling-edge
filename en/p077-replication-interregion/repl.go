// Package replication implements the P077 Cross-Region Replication pattern
// from the book The Scaling Edge: the replica applies the primary's log
// with a lag that is measured, and that becomes the loss in case of
// failover.
// Tested companion code: go test -race ./...
package replication

import "sync"

type Pair struct {
	mu      sync.Mutex
	written int64 // last position written on the primary (Paris)
	applied int64 // last position applied on the replica
	MaxLag  int64 // alert threshold, in writes
}

func (p *Pair) Write() {
	p.mu.Lock()
	p.written++
	p.mu.Unlock()
}

// Ship applies up to n pending writes (asynchronous replication).
func (p *Pair) Ship(n int64) {
	p.mu.Lock()
	p.applied = min(p.written, p.applied+n) // ① the replica follows, behind
	p.mu.Unlock()
}

// Lag is the actual RPO at this moment: what a failover would lose.
func (p *Pair) Lag() (lag int64, alert bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	lag = p.written - p.applied
	return lag, lag > p.MaxLag // ② alert before the outage, not after
}

// Failover promotes the replica; writes not replicated are set aside
// to be reconciled, never overwritten.
func (p *Pair) Failover() (lost int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	lost = p.written - p.applied // ③ to replay or handle by hand
	p.written = p.applied
	return lost
}
