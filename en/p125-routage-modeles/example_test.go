package routing_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p125-routage-modeles"
)

func model(name string, price float64, down bool) routing.Model {
	return routing.Model{Name: name, EurosPerMTok: price,
		Call: func(_ context.Context, p string) (string, int, error) {
			if down {
				return "", 0, errors.New("unavailable")
			}
			return "ok", 2000, nil
		}}
}

func Example() {
	small := model("small", 0.5, false)
	medium := model("medium", 3, false)
	large := model("large", 15, true) // down tonight
	r := routing.Router{
		Routes: map[string]routing.Route{
			"classify": {"classify", []routing.Model{small, medium}},
			"write":    {"write", []routing.Model{large, medium}},
		},
		Default: routing.Route{"default", []routing.Model{medium}},
	}
	for _, kind := range []string{"classify", "write", "summarize"} {
		_, used, cost, err := r.Do(context.Background(), kind, "...")
		fmt.Printf("%-9s %-6s €%.4f %v\n", kind, used, cost, err)
	}
	// Output:
	// classify  small  €0.0010 <nil>
	// write     medium €0.0060 <nil>
	// summarize medium €0.0060 <nil>
}
