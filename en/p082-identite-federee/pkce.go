package oidc

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
)

// Challenge: the client sends the secret's hash at the start of the flow.
func Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier)) // ⑥ S256 method, RFC 7636
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// CheckPKCE: at code exchange, the server requires the secret itself.
func CheckPKCE(challenge, verifier string) bool {
	got := Challenge(verifier)
	// ⑦ a stolen code without the secret cannot be exchanged for a token
	return subtle.ConstantTimeCompare([]byte(got), []byte(challenge)) == 1
}
