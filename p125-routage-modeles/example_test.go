package routage_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p125-routage-modeles"
)

func model(name string, price float64, down bool) routage.Model {
	return routage.Model{Name: name, EurosPerMTok: price,
		Call: func(_ context.Context, p string) (string, int, error) {
			if down {
				return "", 0, errors.New("indisponible")
			}
			return "ok", 2000, nil
		}}
}

func Example() {
	petit := model("petit", 0.5, false)
	moyen := model("moyen", 3, false)
	grand := model("grand", 15, true) // en panne ce soir
	r := routage.Router{
		Routes: map[string]routage.Route{
			"classer": {"classer", []routage.Model{petit, moyen}},
			"rédiger": {"rédiger", []routage.Model{grand, moyen}},
		},
		Default: routage.Route{"défaut", []routage.Model{moyen}},
	}
	for _, kind := range []string{"classer", "rédiger", "résumer"} {
		_, used, cost, err := r.Do(context.Background(), kind, "...")
		fmt.Printf("%-8s %-6s %.4f € %v\n", kind, used, cost, err)
	}
	// Output:
	// classer  petit  0.0010 € <nil>
	// rédiger  moyen  0.0060 € <nil>
	// résumer  moyen  0.0060 € <nil>
}
