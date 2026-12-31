package oidc

import (
	"crypto/ed25519"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// Verify checks an EdDSA JWT; the order of the checks matters.
func (v Verifier) Verify(token string, now time.Time) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrFormat
	}
	hb, _ := b64(parts[0])
	var hdr struct{ Alg, Kid string }
	if json.Unmarshal(hb, &hdr) != nil || hdr.Alg != "EdDSA" {
		return Claims{}, ErrFormat // ① algorithm imposed, never "none"
	}
	key, ok := v.Keys[hdr.Kid] // ② THIS issuer's keys only
	if !ok {
		return Claims{}, ErrKey
	}
	sig, err := b64(parts[2])
	signed := []byte(parts[0] + "." + parts[1])
	if err != nil || !ed25519.Verify(key, signed, sig) {
		return Claims{}, ErrSignature // ③ signature before content
	}
	var c Claims
	cb, _ := b64(parts[1])
	if json.Unmarshal(cb, &c) != nil {
		return Claims{}, ErrFormat
	}
	if c.Iss != v.Issuer || !slices.Contains(c.Aud, v.Audience) {
		return Claims{}, ErrClaims // ④ right issuer, right audience
	}
	t := now.Unix()
	skew := int64(v.Skew / time.Second)
	if t > c.Exp+skew || t+skew < c.Nbf {
		return Claims{}, ErrExpired // ⑤ validity window, with margin
	}
	return c, nil
}
