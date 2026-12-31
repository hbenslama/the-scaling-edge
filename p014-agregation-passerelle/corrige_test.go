package aggregate

import (
	"context"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P014. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Within donne à une partie un délai plus court que le budget commun.
func Within(d time.Duration, p Part) Part {
	fetch := p.Fetch
	p.Fetch = func(ctx context.Context) (any, error) {
		ctx, cancel := context.WithTimeout(ctx, d)
		defer cancel()
		return fetch(ctx)
	}
	return p
}

func TestLoyaltyHasItsOwnTimeout(t *testing.T) {
	slow := func(d time.Duration) func(context.Context) (any, error) {
		return func(ctx context.Context) (any, error) {
			select {
			case <-time.After(d):
				return "ok", nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}
	start := time.Now()
	res, err := Aggregate(context.Background(), 2*time.Second, map[string]Part{
		"order":   {Fetch: slow(10 * time.Millisecond), Required: true},
		"loyalty": Within(50*time.Millisecond, Part{Fetch: slow(time.Second)}),
	})
	if err != nil || len(res.Missing) != 1 || res.Data["order"] != "ok" {
		t.Fatalf("%+v %v", res, err)
	}
	if el := time.Since(start); el > 500*time.Millisecond {
		t.Fatalf("la fidélité a retardé la page: %v", el)
	}
}
