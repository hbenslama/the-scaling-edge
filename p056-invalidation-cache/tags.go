// Package invalidation implémente le pattern P056 Invalidation de cache
// du livre The Scaling Edge : chaque entrée porte des étiquettes ; un
// événement « concert modifié » efface toutes les entrées concernées.
// Code compagnon testé : go test -race ./...
package invalidation

import "sync"

type Cache struct {
	mu   sync.Mutex
	vals map[string]string
	tags map[string]map[string]bool // étiquette -> clés
}

func New() *Cache {
	return &Cache{
		vals: map[string]string{},
		tags: map[string]map[string]bool{},
	}
}

// Set range une valeur et note de quelles données elle dépend.
func (c *Cache) Set(key, v string, tags ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vals[key] = v
	for _, t := range tags {
		if c.tags[t] == nil {
			c.tags[t] = map[string]bool{}
		}
		c.tags[t][key] = true // ① la page dépend de event:e42
	}
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.vals[key]
	return v, ok
}

// OnChanged est appelé par l'abonné à event.changed.
func (c *Cache) OnChanged(tag string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for k := range c.tags[tag] {
		delete(c.vals, k) // ② toutes les vues qui en dépendent
		n++
	}
	delete(c.tags, tag) // ③ rejouer l'événement n'efface plus rien
	return n
}
