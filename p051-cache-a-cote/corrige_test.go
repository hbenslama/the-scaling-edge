package cacheaside

import (
	"sync"
	"testing"
)

// Corrigé de l'exercice de la fiche P051. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Leases : seul le lecteur qui tient encore le bail peut ranger sa valeur.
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
	c.lease[key] = c.next // ① le dernier arrivé prend le bail
	return "", false, c.next
}

func (c *Leases) Set(key, v string, token uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if token == 0 || c.lease[key] != token {
		return false // ② bail perdu : la valeur est peut-être périmée
	}
	delete(c.lease, key)
	c.vals[key] = v
	return true
}

func (c *Leases) Invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.vals, key)
	delete(c.lease, key) // ③ une écriture annule les lectures en cours
}

func TestStaleReaderCannotFillTheCache(t *testing.T) {
	c := &Leases{vals: map[string]string{}, lease: map[string]uint64{}}
	db := "412 seats"
	_, _, slow := c.Get("e42")
	read := db // le lecteur lent lit la base
	db = "sold out"
	c.Invalidate("e42") // puis une écriture passe
	if c.Set("e42", read, slow) {
		t.Fatal("l'ancienne valeur est entrée dans le cache")
	}
	_, _, token := c.Get("e42")
	if !c.Set("e42", db, token) {
		t.Fatal("bail valide refusé")
	}
	if v, hit, _ := c.Get("e42"); !hit || v != "sold out" {
		t.Fatal(v, hit)
	}
}
