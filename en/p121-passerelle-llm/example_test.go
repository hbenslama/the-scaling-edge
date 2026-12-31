package gateway_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p121-passerelle-llm"
)

type fake struct {
	name string
	down bool
}

func (f fake) Name() string { return f.name }

func (f fake) Complete(_ context.Context, p string) (string, int, error) {
	if f.down {
		return "", 0, errors.New("529 overloaded")
	}
	return "answer from " + f.name, 600, nil
}

func Example() {
	g := &gateway.Gateway{
		Providers: []gateway.Provider{fake{"primary", true},
			fake{"backup", false}},
		Quota: map[string]int{"support": 1000},
		Log:   func(s string) { fmt.Println(s) },
	}
	ctx := context.Background()
	for range 3 {
		if _, err := g.Complete(ctx, "support", "Summarize this ticket"); err != nil {
			fmt.Println("refused:", err)
		}
	}
	// Output:
	// team=support provider=primary error=529 overloaded
	// team=support provider=backup tokens=600
	// team=support provider=primary error=529 overloaded
	// team=support provider=backup tokens=600
	// team=support refused=quota
	// refused: token quota reached
}
