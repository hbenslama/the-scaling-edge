// Package timeout implémente le pattern P061 Délai d'expiration du livre
// The Scaling Edge : chaque appel sortant a une durée maximale, prise
// dans le budget de temps qu'il reste à la requête entrante.
// Code compagnon testé : go test -race ./...
package timeout

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrTimeout = errors.New("délai dépassé")

// Budget renvoie le temps accordé à un appel : sa limite propre, mais
// jamais plus que ce qu'il reste à la requête entrante, moins une marge.
func Budget(ctx context.Context, limit, margin time.Duration) time.Duration {
	dl, ok := ctx.Deadline()
	if !ok {
		return limit
	}
	left := time.Until(dl) - margin // ① garder de quoi répondre
	return max(0, min(limit, left))
}

// Call exécute fn avec un délai ; fn doit respecter ctx.
func Call(ctx context.Context, name string, limit time.Duration,
	fn func(context.Context) (string, error)) (string, error) {
	b := Budget(ctx, limit, 20*time.Millisecond)
	if b == 0 {
		return "", fmt.Errorf("%s : %w", name, ErrTimeout) // ② déjà trop tard
	}
	ctx, cancel := context.WithTimeout(ctx, b)
	defer cancel() // ③ libère le minuteur, même en cas de succès
	v, err := fn(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return "", fmt.Errorf("%s : %w", name, ErrTimeout)
	}
	return v, err
}
