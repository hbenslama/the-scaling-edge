// Package rls implémente le pattern P096 Contexte tenant et sécurité au
// niveau ligne du livre The Scaling Edge : le client vient du jeton
// vérifié, voyage dans le contexte, et la couche de données refuse toute
// lecture ou écriture qui ne le porte pas.
// Code compagnon testé : go test -race ./...
package rls

import (
	"context"
	"errors"
)

var (
	ErrNoTenant = errors.New("aucun client dans le contexte")
	ErrCross    = errors.New("ligne d'un autre client")
)

type key struct{}

// WithTenant n'est appelé qu'une fois, par le middleware, d'après le
// jeton vérifié (P082) ; jamais d'après un paramètre de la requête.
func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, key{}, tenant)
}

func TenantFrom(ctx context.Context) (string, error) {
	t, ok := ctx.Value(key{}).(string)
	if !ok || t == "" {
		return "", ErrNoTenant // ① pas de client, pas de données
	}
	return t, nil
}
