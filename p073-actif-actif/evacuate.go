package activeactive

import "sort"

// Evacuate retire une région et rattache ses utilisateurs aux régions
// saines, à tour de rôle. Elle renvoie le nombre d'utilisateurs déplacés.
func (r *Router) Evacuate(lost string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.healthy[lost] = false // ④ plus de trafic vers la région perdue
	var up []string
	for g, ok := range r.healthy {
		if ok {
			up = append(up, g)
		}
	}
	if len(up) == 0 {
		return 0
	}
	sort.Strings(up)
	var users []string
	for u, h := range r.home {
		if h == lost {
			users = append(users, u)
		}
	}
	sort.Strings(users)
	for i, u := range users {
		r.home[u] = up[i%len(up)] // ⑤ répartir, pas tout sur une seule
	}
	return len(users)
}
