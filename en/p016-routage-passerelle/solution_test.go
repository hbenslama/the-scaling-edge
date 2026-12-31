package routing

import (
	"strings"
	"testing"
)

// Solution to the exercise of entry P016. Statement and explanation:
// solutions/, at the root of the repository.

// hasPathPrefix only accepts a whole segment: /api/orders or /api/orders/...
func hasPathPrefix(path, prefix string) bool {
	rest, ok := strings.CutPrefix(path, strings.TrimSuffix(prefix, "/"))
	return ok && (rest == "" || rest[0] == '/')
}

func TestPrefixStopsAtASlash(t *testing.T) {
	for path, want := range map[string]bool{
		"/api/orders": true, "/api/orders/": true, "/api/orders/42": true,
		"/api/ordersX": false, "/api/orders-export": false, "/api": false,
	} {
		if got := hasPathPrefix(path, "/api/orders"); got != want {
			t.Errorf("%s: %v", path, got)
		}
	}
	if !hasPathPrefix("/anything", "/") {
		t.Error("the root must capture everything")
	}
}
