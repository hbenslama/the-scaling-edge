// Package stateless implements the P002 Stateless Service pattern from the
// book The Scaling Edge: the session travels with the request, signed,
// instead of staying in one instance's memory.
// Tested companion code: go test -race ./...
package stateless

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalid  = errors.New("stateless: invalid session")
	ErrExpired  = errors.New("stateless: session expired")
	ErrTooLarge = errors.New("stateless: session too large for a cookie")
)

// MaxCookie: size a browser must at least accept (RFC 6265).
const MaxCookie = 4096

// Session holds only small data. The full cart, detailed permissions and
// anything that grows go into a shared store (Redis).
type Session struct {
	UserID string `json:"uid"`
	CartID string `json:"cart"`
	Expiry int64  `json:"exp"`
}

// Codec signs and verifies sessions. All instances share the key,
// read from a secrets manager (P086), never from the code.
type Codec struct {
	Key []byte
	Now func() time.Time
}

// Encode serializes and signs the session.
func (c Codec) Encode(s Session) (string, error) {
	body, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(body)
	v := payload + "." + c.sign(payload) // ① readable, not modifiable
	if len(v) > MaxCookie {
		return "", ErrTooLarge // ② a sign you need a shared store
	}
	return v, nil
}

// Decode checks signature and expiry, on any instance.
func (c Codec) Decode(v string) (Session, error) {
	payload, sig, ok := strings.Cut(v, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(c.sign(payload))) {
		return Session{}, ErrInvalid // ③ constant-time comparison
	}
	body, err := base64.RawURLEncoding.DecodeString(payload)
	var s Session
	if err != nil || json.Unmarshal(body, &s) != nil {
		return Session{}, ErrInvalid
	}
	if c.Now().Unix() >= s.Expiry {
		return Session{}, ErrExpired
	}
	return s, nil
}

func (c Codec) sign(payload string) string {
	m := hmac.New(sha256.New, c.Key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
