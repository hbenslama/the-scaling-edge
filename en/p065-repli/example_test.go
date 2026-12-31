package fallback_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p065-repli"
)

func Example() {
	down := false
	fetch := func(_ context.Context, u string) ([]string, error) {
		if down {
			return nil, errors.New("recommendations unavailable")
		}
		return []string{"Jazz à Vienne", "Nuits de Fourvière"}, nil
	}
	r := fallback.New(fetch, []string{"This week's best sellers"})
	ctx := context.Background()

	_, src := r.For(ctx, "alice")
	fmt.Println("alice:", src)
	down = true
	v, src := r.For(ctx, "alice")
	fmt.Println("alice:", src, v)
	v, src = r.For(ctx, "bob")
	fmt.Println("bob:", src, v)
	// Output:
	// alice: service
	// alice: last known version [Jazz à Vienne Nuits de Fourvière]
	// bob: default selection [This week's best sellers]
}
