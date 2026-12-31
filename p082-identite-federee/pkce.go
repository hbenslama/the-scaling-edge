package oidc

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
)

// Challenge : le client envoie l'empreinte du secret au début du flux.
func Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier)) // ⑥ méthode S256, RFC 7636
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// CheckPKCE : à l'échange du code, le serveur exige le secret lui-même.
func CheckPKCE(challenge, verifier string) bool {
	got := Challenge(verifier)
	// ⑦ un code volé sans le secret ne s'échange pas contre un jeton
	return subtle.ConstantTimeCompare([]byte(got), []byte(challenge)) == 1
}
