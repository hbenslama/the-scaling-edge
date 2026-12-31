// Package through implémente le pattern P052 Lecture et écriture
// traversantes du livre The Scaling Edge : l'application ne parle qu'au
// cache, qui charge et écrit la base pour elle.
// Code compagnon testé : go test -race ./...
package through

import "sync"

// Loader et Writer sont fournis une fois, à la création du cache.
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

// Get : lecture traversante, le chargement est l'affaire du cache.
func (c *Cache) Get(key string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.m[key]; ok {
		return v, nil
	}
	v, err := c.load(key) // ① un seul code de chargement, partout
	if err != nil {
		return "", err
	}
	c.m[key] = v
	return v, nil
}

// Put : écriture traversante, la base d'abord, puis le cache.
func (c *Cache) Put(key, v string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.write(key, v); err != nil {
		return err // ② base refusée : le cache reste inchangé
	}
	c.m[key] = v // ③ le cache est à jour dès la fin de l'écriture
	return nil
}
