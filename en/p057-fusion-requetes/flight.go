// Package flight implements the P057 Request Coalescing pattern from the
// book The Scaling Edge: when a thousand readers ask for the same missing
// key, only one loads the database, the others wait for its result.
// Tested companion code: go test -race ./...
package flight

import "sync"

type call struct {
	wg   sync.WaitGroup
	val  string
	err  error
	dups int
}

type Group struct {
	mu sync.Mutex
	m  map[string]*call
}

// Do runs fn only once per key at any given moment.
func (g *Group) Do(key string, fn func() (string, error)) (string, error) {
	g.mu.Lock()
	if g.m == nil {
		g.m = map[string]*call{}
	}
	if c, ok := g.m[key]; ok {
		c.dups++
		g.mu.Unlock()
		c.wg.Wait() // ① a load is in progress: wait for it
		return c.val, c.err
	}
	c := &call{}
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock()

	c.val, c.err = fn() // ② the only call to the database
	c.wg.Done()

	g.mu.Lock()
	delete(g.m, key) // ③ the next call reloads, nothing is kept
	g.mu.Unlock()
	return c.val, c.err
}

// Waiting tells how many callers are waiting for the key (metrics, tests).
func (g *Group) Waiting(key string) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	if c, ok := g.m[key]; ok {
		return c.dups
	}
	return 0
}
