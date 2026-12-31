// Package fallback implements the P065 Fallback and Graceful Degradation
// pattern from the book The Scaling Edge: if recommendations do not
// answer, the screen shows the last known version, then a fixed selection,
// but it does show up.
// Tested companion code: go test -race ./...
package fallback

import (
	"context"
	"sync"
)

type Source string

const (
	Live   Source = "service"
	Stale  Source = "last known version"
	Static Source = "default selection"
)

type Recos struct {
	mu      sync.Mutex
	last    map[string][]string
	fetch   func(ctx context.Context, user string) ([]string, error)
	Default []string
}

func New(fetch func(context.Context, string) ([]string, error),
	def []string) *Recos {
	return &Recos{last: map[string][]string{}, fetch: fetch, Default: def}
}

// For always returns a list, and says where it came from.
func (r *Recos) For(ctx context.Context, user string) ([]string, Source) {
	if v, err := r.fetch(ctx, user); err == nil {
		r.mu.Lock()
		r.last[user] = v // ① keep something to fall back on later
		r.mu.Unlock()
		return v, Live
	}
	r.mu.Lock()
	v, ok := r.last[user]
	r.mu.Unlock()
	if ok {
		return v, Stale // ② less fresh, but personal
	}
	return r.Default, Static // ③ generic, but the screen displays
}
