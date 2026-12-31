// Package oidc implémente le pattern P082 Identité fédérée du livre
// The Scaling Edge : l'API ne gère aucun mot de passe ; elle vérifie le
// jeton émis par le fournisseur d'identité, sa signature et ses
// revendications, avant toute autre chose.
// Code compagnon testé : go test -race ./...
package oidc

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"time"
)

var (
	ErrFormat    = errors.New("jeton mal formé")
	ErrKey       = errors.New("clé inconnue pour cet émetteur")
	ErrSignature = errors.New("signature invalide")
	ErrClaims    = errors.New("jeton non destiné à cette API")
	ErrExpired   = errors.New("jeton expiré")
)

type Claims struct {
	Iss string   `json:"iss"`
	Sub string   `json:"sub"`
	Aud []string `json:"aud"`
	Exp int64    `json:"exp"`
	Nbf int64    `json:"nbf"`
}

// Verifier : un émetteur attendu, ses clés publiques, notre audience.
type Verifier struct {
	Issuer   string
	Audience string
	Keys     map[string]ed25519.PublicKey // kid -> clé, depuis le JWKS
	Skew     time.Duration
}

func b64(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}
