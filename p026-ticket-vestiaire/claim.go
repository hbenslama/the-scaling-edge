// Package claim implémente le pattern P026 Ticket de vestiaire du livre
// The Scaling Edge : un contenu trop gros pour la file va dans un
// stockage objet ; seul un ticket, sa référence, voyage dans le message.
// Code compagnon testé : go test -race ./...
package claim

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// Store : un stockage objet (S3, Blob Storage, Cloud Storage).
type Store interface {
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
}

// Message : le contenu en ligne, ou un ticket vers le stockage.
type Message struct {
	Body []byte `json:"body,omitempty"`
	Ref  string `json:"ref,omitempty"`
	Hash string `json:"sha256"`
}

// Check met de côté ce qui dépasse limit octets.
func Check(ctx context.Context, s Store, data []byte,
	limit int) (Message, error) {
	sum := sha256.Sum256(data)
	h := hex.EncodeToString(sum[:])
	if len(data) <= limit {
		return Message{Body: data, Hash: h}, nil // ① petit : en ligne
	}
	key := "claims/" + h // ② clé dérivée du contenu
	if err := s.Put(ctx, key, data); err != nil {
		return Message{}, fmt.Errorf("claim: dépôt : %w", err)
	}
	return Message{Ref: key, Hash: h}, nil
}

var ErrTampered = errors.New("claim: contenu modifié ou corrompu")

// Redeem récupère le contenu et vérifie qu'il n'a pas changé.
func Redeem(ctx context.Context, s Store, m Message) ([]byte, error) {
	data := m.Body
	if m.Ref != "" {
		var err error
		if data, err = s.Get(ctx, m.Ref); err != nil {
			return nil, fmt.Errorf("claim: retrait : %w", err)
		}
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != m.Hash { // ③ intégrité vérifiée
		return nil, ErrTampered
	}
	return data, nil
}
