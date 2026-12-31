package fallback_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p065-repli"
)

func Example() {
	down := false
	fetch := func(_ context.Context, u string) ([]string, error) {
		if down {
			return nil, errors.New("recommandations indisponibles")
		}
		return []string{"Jazz à Vienne", "Nuits de Fourvière"}, nil
	}
	r := fallback.New(fetch, []string{"Les plus vendus cette semaine"})
	ctx := context.Background()

	_, src := r.For(ctx, "alice")
	fmt.Println("alice :", src)
	down = true
	v, src := r.For(ctx, "alice")
	fmt.Println("alice :", src, v)
	v, src = r.For(ctx, "bob")
	fmt.Println("bob :", src, v)
	// Output:
	// alice : service
	// alice : dernière version connue [Jazz à Vienne Nuits de Fourvière]
	// bob : sélection par défaut [Les plus vendus cette semaine]
}
