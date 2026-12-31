package invalidation

import (
	"errors"
	"testing"
)

// Solution to the exercise of entry P056. Statement and explanation:
// solutions/, at the root of the repository.

// Chain clears from the inner cache to the edge: the other way round, the CDN would reload
// the old value still sitting behind it.
type Chain struct {
	App   *Cache
	Purge func(tag string) error // call to the CDN's API
}

func (c Chain) OnChanged(tag string) error {
	c.App.OnChanged(tag)
	return c.Purge(tag) // on error: do not ack the event, it will be redelivered
}

func TestPurgeRunsAfterTheAppCache(t *testing.T) {
	app := New()
	app.Set("page:e42", "old", "event:e42")
	fail := true
	c := Chain{App: app, Purge: func(tag string) error {
		if _, ok := app.Get("page:e42"); ok || tag != "event:e42" {
			t.Fatal("the inner cache must be cleared before the CDN")
		}
		if fail {
			fail = false
			return errors.New("503")
		}
		return nil
	}}
	if c.OnChanged("event:e42") == nil {
		t.Fatal("the purge failure must surface")
	}
	if err := c.OnChanged("event:e42"); err != nil {
		t.Fatal("redelivery:", err)
	}
}
