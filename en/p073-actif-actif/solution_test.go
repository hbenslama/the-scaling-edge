package activeactive

import "testing"

// Solution to the exercise of entry P073. Statement and explanation:
// solutions/, at the root of the repository.

// Homes remembers the original region during the evacuation.
type Homes struct {
	*Router
	origin map[string]string
	busy   map[string]bool // purchase in progress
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

// NewSession brings the user home if their region is healthy and they are not buying.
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
		t.Fatal("Paris is still down")
	}
	h.healthy["paris"] = true // restored, and its replication caught up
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
