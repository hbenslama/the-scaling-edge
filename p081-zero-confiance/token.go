// Package zerotrust implémente le pattern P081 Zéro confiance du livre
// The Scaling Edge : un point d'application de politique (PEP) qui vérifie
// chaque requête. Code compagnon testé : go test -race ./...
package zerotrust

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var ErrToken = errors.New("zerotrust: jeton invalide")

// Claims : ce que le jeton affirme sur le sujet et son appareil.
type Claims struct {
	Subject  string   `json:"sub"`
	Audience string   `json:"aud"`
	Expiry   int64    `json:"exp"`
	Roles    []string `json:"roles"`
	Device   string   `json:"device"` // "managed" : attesté par le MDM
	MFA      bool     `json:"mfa"`
}

// Verify contrôle un jeton JWT signé en EdDSA (RFC 8037).
func Verify(
	token string, key ed25519.PublicKey, aud string, now time.Time,
) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrToken
	}
	var h struct {
		Alg string `json:"alg"`
	}
	if decode(parts[0], &h) != nil || h.Alg != "EdDSA" {
		return Claims{}, ErrToken // ① algorithme imposé, jamais lu du client
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	signed := []byte(parts[0] + "." + parts[1])
	if err != nil || !ed25519.Verify(key, signed, sig) {
		return Claims{}, ErrToken
	}
	var c Claims
	if decode(parts[1], &c) != nil {
		return Claims{}, ErrToken
	}
	if c.Audience != aud || now.Unix() >= c.Expiry {
		return Claims{}, ErrToken // ② bon destinataire, encore valide
	}
	return c, nil
}

func decode(part string, v any) error {
	b, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
