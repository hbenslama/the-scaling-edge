package cacheaside

import (
	"sync"
	"testing"
)

// Solution to the exercise of entry P051. Statement and explanation:
// solutions/, at the root of the repository.

// Leases : only the reader still holding the lease may store its value.
type Leases struct {
	mu    sync.Mutex
	vals  map[string]string
	lease map[string]uint64
	next  uint64
}

func (c *Leases) Get(key string) (v string, hit bool, token uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.vals[key]; ok {
		return v, true, 0
	}
	c.next++
	c.lease[key] = c.next // ① the latest comer takes the lease
	return "", false, c.next
}

func (c *Leases) Set(key, v string, token uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if token == 0 || c.lease[key] != token {
		return false // ② lease lost: the value may be stale
	}
	delete(c.lease, key)
	c.vals[key] = v
	return true
}

func (c *Leases) Invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.vals, key)
	delete(c.lease, key) // ③ a write cancels the reads in progress
}

func TestStaleReaderCannotFillTheCache(t *testing.T) {
	c := &Leases{vals: map[string]string{}, lease: map[string]uint64{}}
	db := "412 seats"
	_, _, slow := c.Get("e42")
	read := db // the slow reader reads the database
	db = "sold out"
	c.Invalidate("e42") // then a write goes through
	if c.Set("e42", read, slow) {
		t.Fatal("the old value entered the cache")
	}
	_, _, token := c.Get("e42")
	if !c.Set("e42", db, token) {
		t.Fatal("valid lease refused")
	}
	if v, hit, _ := c.Get("e42"); !hit || v != "sold out" {
		t.Fatal(v, hit)
	}
}
