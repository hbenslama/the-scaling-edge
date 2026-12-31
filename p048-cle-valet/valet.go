// Package valet implémente le pattern P048 Clé de valet du livre
// The Scaling Edge : le service signe une URL limitée (un fichier, une
// méthode, une durée) ; le client envoie l'affiche directement au stockage.
// Code compagnon testé : go test -race ./...
package valet

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

var (
	ErrExpired   = errors.New("clé expirée")
	ErrSignature = errors.New("signature invalide")
)

// Signer détient le secret partagé avec le stockage, jamais le client.
type Signer struct{ secret []byte }

func NewSigner(secret []byte) *Signer { return &Signer{secret: secret} }

func (s *Signer) mac(method, path string, exp int64) string {
	m := hmac.New(sha256.New, s.secret)
	fmt.Fprintf(m, "%s\n%s\n%d", method, path, exp)
	return hex.EncodeToString(m.Sum(nil))
}

// Grant donne au client une URL valable pour une méthode, un chemin
// et une durée.
func (s *Signer) Grant(method, path string, ttl time.Duration,
	now time.Time) string {
	exp := now.Add(ttl).Unix() // ① durée courte
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", s.mac(method, path, exp)) // ② méthode et chemin signés
	return path + "?" + q.Encode()
}

// Check est exécuté par le stockage avant d'accepter la requête.
func (s *Signer) Check(method, rawURL string, now time.Time) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	exp, err := strconv.ParseInt(u.Query().Get("exp"), 10, 64)
	if err != nil || now.Unix() > exp {
		return ErrExpired
	}
	want := s.mac(method, u.Path, exp)
	got := u.Query().Get("sig")
	if !hmac.Equal([]byte(want), []byte(got)) { // ③ temps constant
		return ErrSignature
	}
	return nil
}
