// Package rls implements the P096 Tenant Context and Row-Level Security
// pattern from the book The Scaling Edge: the customer comes from the
// verified token, travels in the context, and the data layer refuses any
// read or write that does not carry it.
// Tested companion code: go test -race ./...
package rls

import (
	"context"
	"errors"
)

var (
	ErrNoTenant = errors.New("no customer in the context")
	ErrCross    = errors.New("row of another customer")
)

type key struct{}

// WithTenant is called only once, by the middleware, from the
// verified token (P082); never from a request parameter.
func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, key{}, tenant)
}

func TenantFrom(ctx context.Context) (string, error) {
	t, ok := ctx.Value(key{}).(string)
	if !ok || t == "" {
		return "", ErrNoTenant // ① no client, no data
	}
	return t, nil
}
