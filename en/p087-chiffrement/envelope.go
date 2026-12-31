// Package envelope implements the P087 Encryption in Transit and at Rest
// pattern from the book The Scaling Edge: each object has its data key,
// itself encrypted by a master key that never leaves the KMS.
// Tested companion code: go test -race ./...
package envelope

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

var ErrUnknownKey = errors.New("master key unknown or disabled")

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
		return nil, errors.New("ciphertext too short")
	}
	return gcm.Open(nil, sealed[:n], sealed[n:], nil)
}

// KMS simulates the key service: master keys stay in it.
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
