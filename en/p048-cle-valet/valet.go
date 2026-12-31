// Package valet implements the P048 Valet Key pattern from the book The
// Scaling Edge: the service signs a limited URL (one file, one method, one
// duration); the client sends the poster straight to storage.
// Tested companion code: go test -race ./...
package valet

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

var (
	ErrExpired   = errors.New("key expired")
	ErrSignature = errors.New("invalid signature")
)

// Signer holds the secret shared with the storage, never the client.
type Signer struct{ secret []byte }

func NewSigner(secret []byte) *Signer { return &Signer{secret: secret} }

func (s *Signer) mac(method, path string, exp int64) string {
	m := hmac.New(sha256.New, s.secret)
	fmt.Fprintf(m, "%s\n%s\n%d", method, path, exp)
	return hex.EncodeToString(m.Sum(nil))
}

// Grant gives the client a URL valid for one method, one path
// and one duration.
func (s *Signer) Grant(method, path string, ttl time.Duration,
	now time.Time) string {
	exp := now.Add(ttl).Unix() // ① short duration
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", s.mac(method, path, exp)) // ② method and path signed
	return path + "?" + q.Encode()
}

// Check runs in the storage service before it accepts the request.
func (s *Signer) Check(method, rawURL string, now time.Time) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	exp, err := strconv.ParseInt(u.Query().Get("exp"), 10, 64)
	if err != nil || now.Unix() > exp {
		return ErrExpired
	}
	want := s.mac(method, u.Path, exp)
	got := u.Query().Get("sig")
	if !hmac.Equal([]byte(want), []byte(got)) { // ③ constant time
		return ErrSignature
	}
	return nil
}
