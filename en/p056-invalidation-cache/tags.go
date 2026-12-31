// Package invalidation implements the P056 Cache Invalidation pattern from
// the book The Scaling Edge: each entry carries tags; a "concert changed"
// event clears every entry concerned.
// Tested companion code: go test -race ./...
package invalidation

import "sync"

type Cache struct {
	mu   sync.Mutex
	vals map[string]string
	tags map[string]map[string]bool // tag -> keys
}

func New() *Cache {
	return &Cache{
		vals: map[string]string{},
		tags: map[string]map[string]bool{},
	}
}

// Set stores a value and records which data it depends on.
func (c *Cache) Set(key, v string, tags ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vals[key] = v
	for _, t := range tags {
		if c.tags[t] == nil {
			c.tags[t] = map[string]bool{}
		}
		c.tags[t][key] = true // ① the page depends on event:e42
	}
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.vals[key]
	return v, ok
}

// OnChanged is called by the event.changed subscriber.
func (c *Cache) OnChanged(tag string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for k := range c.tags[tag] {
		delete(c.vals, k) // ② every view that depends on it
		n++
	}
	delete(c.tags, tag) // ③ replaying the event deletes nothing more
	return n
}
