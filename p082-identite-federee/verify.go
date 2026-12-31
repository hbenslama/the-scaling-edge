package oidc

import (
	"crypto/ed25519"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// Verify contrôle un JWT EdDSA ; l'ordre des contrôles compte.
func (v Verifier) Verify(token string, now time.Time) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrFormat
	}
	hb, _ := b64(parts[0])
	var hdr struct{ Alg, Kid string }
	if json.Unmarshal(hb, &hdr) != nil || hdr.Alg != "EdDSA" {
		return Claims{}, ErrFormat // ① algorithme imposé, jamais « none »
	}
	key, ok := v.Keys[hdr.Kid] // ② les clés de CET émetteur seulement
	if !ok {
		return Claims{}, ErrKey
	}
	sig, err := b64(parts[2])
	signed := []byte(parts[0] + "." + parts[1])
	if err != nil || !ed25519.Verify(key, signed, sig) {
		return Claims{}, ErrSignature // ③ la signature avant le contenu
	}
	var c Claims
	cb, _ := b64(parts[1])
	if json.Unmarshal(cb, &c) != nil {
		return Claims{}, ErrFormat
	}
	if c.Iss != v.Issuer || !slices.Contains(c.Aud, v.Audience) {
		return Claims{}, ErrClaims // ④ bon émetteur, bonne audience
	}
	t := now.Unix()
	skew := int64(v.Skew / time.Second)
	if t > c.Exp+skew || t+skew < c.Nbf {
		return Claims{}, ErrExpired // ⑤ fenêtre de validité, avec marge
	}
	return c, nil
}
