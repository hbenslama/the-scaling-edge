// Package stateless implémente le pattern P002 Service sans état du livre
// The Scaling Edge : la session voyage avec la requête, signée, au lieu de
// rester dans la mémoire d'une instance. Code compagnon : go test -race ./...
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
	ErrInvalid  = errors.New("stateless: session invalide")
	ErrExpired  = errors.New("stateless: session expirée")
	ErrTooLarge = errors.New("stateless: session trop lourde pour un cookie")
)

// MaxCookie : taille qu'un navigateur doit au moins accepter (RFC 6265).
const MaxCookie = 4096

// Session ne contient que de petites données. Le panier complet, les droits
// détaillés et tout ce qui grossit vont dans un magasin partagé (Redis).
type Session struct {
	UserID string `json:"uid"`
	CartID string `json:"cart"`
	Expiry int64  `json:"exp"`
}

// Codec signe et vérifie les sessions. Toutes les instances partagent la clé,
// lue dans un gestionnaire de secrets (P086), jamais dans le code.
type Codec struct {
	Key []byte
	Now func() time.Time
}

// Encode sérialise et signe la session.
func (c Codec) Encode(s Session) (string, error) {
	body, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(body)
	v := payload + "." + c.sign(payload) // ① lisible, pas modifiable
	if len(v) > MaxCookie {
		return "", ErrTooLarge // ② signe qu'il faut un magasin partagé
	}
	return v, nil
}

// Decode vérifie signature et expiration, sur n'importe quelle instance.
func (c Codec) Decode(v string) (Session, error) {
	payload, sig, ok := strings.Cut(v, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(c.sign(payload))) {
		return Session{}, ErrInvalid // ③ comparaison à temps constant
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
