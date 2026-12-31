// Package zerotrust implements the P081 Zero Trust pattern from the book
// The Scaling Edge: a policy enforcement point (PEP) that verifies every
// request.
// Tested companion code: go test -race ./...
package zerotrust

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var ErrToken = errors.New("zerotrust: invalid token")

// Claims: what the token states about the subject and their device.
type Claims struct {
	Subject  string   `json:"sub"`
	Audience string   `json:"aud"`
	Expiry   int64    `json:"exp"`
	Roles    []string `json:"roles"`
	Device   string   `json:"device"` // "managed": attested by the MDM
	MFA      bool     `json:"mfa"`
}

// Verify checks a JWT signed with EdDSA (RFC 8037).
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
		return Claims{}, ErrToken // ① imposed, never read from the client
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
		return Claims{}, ErrToken // ② right audience, still valid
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
