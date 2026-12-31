package activeactive

import "testing"

// Corrigé de l'exercice de la fiche P073. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Homes se souvient de la région d'origine pendant l'évacuation.
type Homes struct {
	*Router
	origin map[string]string
	busy   map[string]bool // achat en cours
}

func (h *Homes) Evacuate(lost string) int {
	h.mu.Lock()
	for u, g := range h.home {
		if g == lost && h.origin[u] == "" {
			h.origin[u] = lost
		}
	}
	h.mu.Unlock()
	return h.Router.Evacuate(lost)
}

// NewSession ramène l'utilisateur chez lui si sa région va bien et qu'il n'achète pas.
func (h *Homes) NewSession(user string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if o := h.origin[user]; o != "" && h.healthy[o] && !h.busy[user] {
		h.home[user] = o
		delete(h.origin, user)
	}
}

func TestUsersGoHomeBetweenSessions(t *testing.T) {
	h := &Homes{Router: New("paris", "montreal"), origin: map[string]string{}, busy: map[string]bool{"bob": true}}
	h.Attach("alice", "paris")
	h.Attach("bob", "paris")
	h.Evacuate("paris")
	where := func(u string) string { g, _ := h.Route(u, "", true); return g }
	h.NewSession("alice")
	if where("alice") != "montreal" {
		t.Fatal("Paris est encore en panne")
	}
	h.healthy["paris"] = true // rétablie, et sa réplication à jour
	h.NewSession("alice")
	h.NewSession("bob")
	if where("alice") != "paris" || where("bob") != "montreal" {
		t.Fatal(where("alice"), where("bob"))
	}
	delete(h.busy, "bob")
	h.NewSession("bob")
	if where("bob") != "paris" {
		t.Fatal(where("bob"))
	}
}
