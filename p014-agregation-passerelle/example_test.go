package aggregate_test

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	ag "github.com/hbenslama/the-scaling-edge/p014-agregation-passerelle"
)

func after(v any, d time.Duration) func(context.Context) (any, error) {
	return func(ctx context.Context) (any, error) {
		select {
		case <-time.After(d):
			return v, nil
		case <-ctx.Done():
			return nil, ctx.Err() // le budget est épuisé
		}
	}
}

func Example() {
	ms := time.Millisecond
	res, err := ag.Aggregate(context.Background(), 150*ms,
		map[string]ag.Part{
			"order":   {Fetch: after("CMD-81", 40*ms), Required: true},
			"tickets": {Fetch: after(2, 60*ms), Required: true},
			"loyalty": {Fetch: after(120, 2000*ms)}, // trop lent
		})
	b, _ := json.Marshal(res)
	fmt.Println(string(b), err)
	// Output:
	// {"data":{"order":"CMD-81","tickets":2},"missing":["loyalty"]} <nil>
}
