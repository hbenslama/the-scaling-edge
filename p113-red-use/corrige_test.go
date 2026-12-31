package reduse

import (
	"sync"
	"testing"
)

// Corrigé de l'exercice de la fiche P113. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Codes compte les réponses par route et par code de statut.
type Codes struct {
	mu sync.Mutex
	n  map[string]map[int]int
}

func (c *Codes) Add(route string, code int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n[route] == nil {
		c.n[route] = map[int]int{}
	}
	c.n[route][code]++
}

// ErrRate ne compte que les 5xx : un 404 ou un 429 n'est pas une panne du service.
func (c *Codes) ErrRate(route string) float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	total, bad := 0, 0
	for code, n := range c.n[route] {
		total += n
		if code >= 500 {
			bad += n
		}
	}
	if total == 0 {
		return 0
	}
	return float64(bad) / float64(total)
}

func TestCodesSeparateClientAndServerErrors(t *testing.T) {
	c := &Codes{n: map[string]map[int]int{}}
	for code, n := range map[int]int{200: 900, 404: 60, 429: 30, 503: 10} {
		for range n {
			c.Add("/tickets/{id}", code)
		}
	}
	if r := c.ErrRate("/tickets/{id}"); r != 0.01 {
		t.Fatal(r)
	}
	if c.n["/tickets/{id}"][429] != 30 || c.ErrRate("/unknown") != 0 {
		t.Fatalf("%v", c.n)
	}
}
