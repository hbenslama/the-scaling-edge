// Package waf implements the P089 Web Application Firewall and DDoS
// Protection pattern from the book The Scaling Edge: at the edge, rules
// discard known attacks and a token bucket per address limits the rate,
// before the request costs the origin anything.
// Tested companion code: go test -race ./...
package waf

import (
	"regexp"
	"sync"
	"time"
)

var rules = []*regexp.Regexp{
	regexp.MustCompile(`(?i)'\s*or\s+1\s*=\s*1`), // classic SQL injection
	regexp.MustCompile(`(?i)<script`),            // reflected XSS
	regexp.MustCompile(`\.\./`),                  // directory traversal
}

type bucket struct {
	tokens float64
	last   time.Time
}

type Firewall struct {
	mu      sync.Mutex
	Rate    float64 // tokens per second
	Burst   float64
	buckets map[string]*bucket
}

// Check returns "" if the request passes, or the reason for blocking.
func (f *Firewall) Check(ip, query string, now time.Time) string {
	for _, r := range rules {
		if r.MatchString(query) {
			return "rule" // ① known attack signature
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.buckets == nil {
		f.buckets = map[string]*bucket{}
	}
	b, ok := f.buckets[ip]
	if !ok {
		b = &bucket{tokens: f.Burst, last: now}
		f.buckets[ip] = b
	}
	b.tokens = min(f.Burst, b.tokens+now.Sub(b.last).Seconds()*f.Rate) // ②
	b.last = now
	if b.tokens < 1 {
		return "rate" // ③ 429 at the edge, the origin never knows
	}
	b.tokens--
	return ""
}
