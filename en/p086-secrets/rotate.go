// Package secrets implements the P086 Secrets Management and Rotation
// pattern from the book The Scaling Edge: the secret lives in a vault,
// rotates regularly, and the old one stays accepted for a grace period.
// Tested companion code: go test -race ./...
package secrets

import (
	"crypto/hmac"
	"crypto/sha256"
	"sync"
	"time"
)

// Rotator keeps the current secret and the previous one.
type Rotator struct {
	mu       sync.Mutex
	current  []byte
	previous []byte
	until    time.Time // end of the previous secret's grace period
	Grace    time.Duration
}

// Rotate installs a new secret, read from the vault.
func (r *Rotator) Rotate(next []byte, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.previous, r.current = r.current, next // ① two active versions
	r.until = now.Add(r.Grace)
}

func sign(key, msg []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(msg)
	return m.Sum(nil)
}

// Sign always signs with the current secret.
func (r *Rotator) Sign(msg []byte) []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return sign(r.current, msg)
}

// Verify accepts the current one, and the previous one during grace.
func (r *Rotator) Verify(msg, mac []byte, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if hmac.Equal(mac, sign(r.current, msg)) {
		return true
	}
	if r.previous != nil && now.Before(r.until) { // ② switch with no outage
		return hmac.Equal(mac, sign(r.previous, msg))
	}
	return false // ③ after the grace period, the old secret is worthless
}
