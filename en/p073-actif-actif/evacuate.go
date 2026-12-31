package activeactive

import "sort"

// Evacuate removes a region and attaches its users to the healthy
// regions, in turn. It returns the number of users moved.
func (r *Router) Evacuate(lost string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.healthy[lost] = false // ④ no more traffic to the lost region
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
		r.home[u] = up[i%len(up)] // ⑤ spread out, not all on one
	}
	return len(users)
}
