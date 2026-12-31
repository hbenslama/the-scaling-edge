// Package cdn implements the P054 Content Delivery Network pattern from
// the book The Scaling Edge: a point of presence keeps the responses the
// origin declares shareable, for as long as it says.
// Tested companion code: go test -race ./...
package cdn

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

// Response: what the origin returns.
type Response struct {
	Body         string
	CacheControl string
}

type Origin func(path string) Response

type stored struct {
	r   Response
	exp time.Time
}

// Edge: a point of presence, close to the users.
type Edge struct {
	mu     sync.Mutex
	m      map[string]stored
	origin Origin
	Now    func() time.Time
	Misses int // requests sent to the origin
}

func NewEdge(o Origin) *Edge {
	return &Edge{m: map[string]stored{}, origin: o, Now: time.Now}
}

// shared returns the sharing duration announced by the origin.
func shared(cc string) (time.Duration, bool) {
	if strings.Contains(cc, "private") || strings.Contains(cc, "no-store") {
		return 0, false // ① never a personal response at the edge
	}
	for _, d := range strings.Split(cc, ",") {
		d = strings.TrimSpace(d)
		if s, ok := strings.CutPrefix(d, "s-maxage="); ok {
			n, err := strconv.Atoi(s)
			return time.Duration(n) * time.Second, err == nil
		}
	}
	return 0, false
}

func (e *Edge) Get(path string) Response {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s, ok := e.m[path]; ok && e.Now().Before(s.exp) {
		return s.r // ② served from the point of presence
	}
	e.Misses++
	r := e.origin(path) // ③ round trip to the origin region
	if ttl, ok := shared(r.CacheControl); ok {
		e.m[path] = stored{r, e.Now().Add(ttl)}
	}
	return r
}
