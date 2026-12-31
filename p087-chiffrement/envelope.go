// Package envelope implémente le pattern P087 Chiffrement en transit et
// au repos du livre The Scaling Edge : chaque objet a sa clé de données,
// elle-même chiffrée par une clé maîtresse qui ne quitte jamais le KMS.
// Code compagnon testé : go test -race ./...
package envelope

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

var ErrUnknownKey = errors.New("clé maîtresse inconnue ou désactivée")

func seal(key, plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	rand.Read(nonce)
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

func open(key, sealed []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, _ := cipher.NewGCM(block)
	n := gcm.NonceSize()
	if len(sealed) < n {
		return nil, errors.New("chiffré trop court")
	}
	return gcm.Open(nil, sealed[:n], sealed[n:], nil)
}

// KMS simule le service de clés : les clés maîtresses y restent.
type KMS struct {
	keys map[string][]byte
}

func NewKMS() *KMS {
	return &KMS{keys: map[string][]byte{}}
}

func (k *KMS) Create(id string) {
	key := make([]byte, 32)
	rand.Read(key)
	k.keys[id] = key
}

func (k *KMS) Disable(id string) {
	delete(k.keys, id)
}

var randRead = rand.Read
