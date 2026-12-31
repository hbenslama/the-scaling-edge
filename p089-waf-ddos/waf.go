// Package waf implémente le pattern P089 Pare-feu applicatif et
// protection DDoS du livre The Scaling Edge : en bordure, des règles
// écartent les attaques connues et un seau de jetons par adresse limite
// le débit, avant que la requête ne coûte quoi que ce soit à l'origine.
// Code compagnon testé : go test -race ./...
package waf

import (
	"regexp"
	"sync"
	"time"
)

var rules = []*regexp.Regexp{
	regexp.MustCompile(`(?i)'\s*or\s+1\s*=\s*1`), // injection SQL classique
	regexp.MustCompile(`(?i)<script`),            // XSS réfléchi
	regexp.MustCompile(`\.\./`),                  // remontée de répertoire
}

type bucket struct {
	tokens float64
	last   time.Time
}

type Firewall struct {
	mu      sync.Mutex
	Rate    float64 // jetons par seconde
	Burst   float64
	buckets map[string]*bucket
}

// Check renvoie "" si la requête passe, ou la raison du blocage.
func (f *Firewall) Check(ip, query string, now time.Time) string {
	for _, r := range rules {
		if r.MatchString(query) {
			return "règle" // ① signature d'attaque connue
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
		return "débit" // ③ 429 en bordure, l'origine n'en sait rien
	}
	b.tokens--
	return ""
}
