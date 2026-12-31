// Package through implements the P052 Read-Through and Write-Through
// pattern from the book The Scaling Edge: the application only talks to
// the cache, which loads from and writes to the database for it.
// Tested companion code: go test -race ./...
package through

import "sync"

// Loader and Writer are provided once, when the cache is created.
type Loader func(key string) (string, error)
type Writer func(key, v string) error

type Cache struct {
	mu    sync.Mutex
	m     map[string]string
	load  Loader
	write Writer
}

func New(load Loader, write Writer) *Cache {
	return &Cache{m: map[string]string{}, load: load, write: write}
}

// Get: read-through, loading is the cache's business.
func (c *Cache) Get(key string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.m[key]; ok {
		return v, nil
	}
	v, err := c.load(key) // ① a single loading code, everywhere
	if err != nil {
		return "", err
	}
	c.m[key] = v
	return v, nil
}

// Put: write-through, the database first, then the cache.
func (c *Cache) Put(key, v string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.write(key, v); err != nil {
		return err // ② database refused: the cache is unchanged
	}
	c.m[key] = v // ③ the cache is current as soon as the write ends
	return nil
}
