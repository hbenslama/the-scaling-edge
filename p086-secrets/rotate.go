// Package secrets implémente le pattern P086 Gestion et rotation des
// secrets du livre The Scaling Edge : le secret vit dans un coffre, tourne
// régulièrement, et l'ancien reste accepté le temps d'une période de grâce.
// Code compagnon testé : go test -race ./...
package secrets

import (
	"crypto/hmac"
	"crypto/sha256"
	"sync"
	"time"
)

// Rotator garde le secret courant et le précédent.
type Rotator struct {
	mu       sync.Mutex
	current  []byte
	previous []byte
	until    time.Time // fin de la période de grâce du précédent
	Grace    time.Duration
}

// Rotate installe un nouveau secret, lu dans le coffre.
func (r *Rotator) Rotate(next []byte, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.previous, r.current = r.current, next // ① deux versions actives
	r.until = now.Add(r.Grace)
}

func sign(key, msg []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(msg)
	return m.Sum(nil)
}

// Sign signe toujours avec le secret courant.
func (r *Rotator) Sign(msg []byte) []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return sign(r.current, msg)
}

// Verify accepte le courant, et le précédent pendant la grâce.
func (r *Rotator) Verify(msg, mac []byte, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if hmac.Equal(mac, sign(r.current, msg)) {
		return true
	}
	if r.previous != nil && now.Before(r.until) { // ② bascule sans coupure
		return hmac.Equal(mac, sign(r.previous, msg))
	}
	return false // ③ après la grâce, l'ancien secret ne vaut plus rien
}
