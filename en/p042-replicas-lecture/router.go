// Package replicas implements the P042 Read Replicas pattern from the book
// The Scaling Edge: reads go to replicas, except when replication lag
// would make the author of a write read stale data.
// Tested companion code: go test -race ./...
package replicas

import (
	"sync/atomic"
	"time"
)

// Router chooses between the primary database and its replicas.
type Router struct {
	Primary  string
	Replicas []string
	Lag      func() time.Duration // maximum measured replica lag
	MaxLag   time.Duration        // beyond this, replicas are skipped
	next     atomic.Uint64
}

// Read returns the database to read. lastWrite is the time of the
// user's last write (zero if they wrote nothing recently).
func (r *Router) Read(lastWrite, now time.Time) string {
	lag := r.Lag()
	if len(r.Replicas) == 0 || lag > r.MaxLag {
		return r.Primary // ① replicas too far behind: primary
	}
	if !lastWrite.IsZero() && now.Sub(lastWrite) <= lag {
		return r.Primary // ② their own write is not copied yet
	}
	i := r.next.Add(1) % uint64(len(r.Replicas)) // ③ round robin
	return r.Replicas[i]
}

// Write always goes to the primary.
func (r *Router) Write() string { return r.Primary }
