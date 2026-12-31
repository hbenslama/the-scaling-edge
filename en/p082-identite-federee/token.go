// Package oidc implements the P082 Federated Identity pattern from the
// book The Scaling Edge: the API manages no password; it verifies the
// token issued by the identity provider, its signature and its claims,
// before anything else.
// Tested companion code: go test -race ./...
package oidc

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"time"
)

var (
	ErrFormat    = errors.New("malformed token")
	ErrKey       = errors.New("unknown key for this issuer")
	ErrSignature = errors.New("invalid signature")
	ErrClaims    = errors.New("token not intended for this API")
	ErrExpired   = errors.New("token expired")
)

type Claims struct {
	Iss string   `json:"iss"`
	Sub string   `json:"sub"`
	Aud []string `json:"aud"`
	Exp int64    `json:"exp"`
	Nbf int64    `json:"nbf"`
}

// Verifier: one expected issuer, its public keys, our audience.
type Verifier struct {
	Issuer   string
	Audience string
	Keys     map[string]ed25519.PublicKey // kid -> key, from the JWKS
	Skew     time.Duration
}

func b64(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}
