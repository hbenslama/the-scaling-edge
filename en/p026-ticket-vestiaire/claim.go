// Package claim implements the P026 Claim Check pattern from the book The
// Scaling Edge: content too large for the queue goes to object storage;
// only a ticket, its reference, travels in the message.
// Tested companion code: go test -race ./...
package claim

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// Store: an object storage (S3, Blob Storage, Cloud Storage).
type Store interface {
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
}

// Message: the content inline, or a ticket to the storage.
type Message struct {
	Body []byte `json:"body,omitempty"`
	Ref  string `json:"ref,omitempty"`
	Hash string `json:"sha256"`
}

// Check sets aside anything larger than limit bytes.
func Check(ctx context.Context, s Store, data []byte,
	limit int) (Message, error) {
	sum := sha256.Sum256(data)
	h := hex.EncodeToString(sum[:])
	if len(data) <= limit {
		return Message{Body: data, Hash: h}, nil // ① small: inline
	}
	key := "claims/" + h // ② key derived from content
	if err := s.Put(ctx, key, data); err != nil {
		return Message{}, fmt.Errorf("claim: put: %w", err)
	}
	return Message{Ref: key, Hash: h}, nil
}

var ErrTampered = errors.New("claim: content modified or corrupted")

// Redeem fetches the content and checks it has not changed.
func Redeem(ctx context.Context, s Store, m Message) ([]byte, error) {
	data := m.Body
	if m.Ref != "" {
		var err error
		if data, err = s.Get(ctx, m.Ref); err != nil {
			return nil, fmt.Errorf("claim: get: %w", err)
		}
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != m.Hash { // ③ integrity checked
		return nil, ErrTampered
	}
	return data, nil
}
