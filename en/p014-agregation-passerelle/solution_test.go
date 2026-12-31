package aggregate

import (
	"context"
	"testing"
	"time"
)

// Solution to the exercise of entry P014. Statement and explanation:
// solutions/, at the root of the repository.

// Within gives a part a shorter timeout than the shared budget.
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
		t.Fatalf("loyalty delayed the page: %v", el)
	}
}
