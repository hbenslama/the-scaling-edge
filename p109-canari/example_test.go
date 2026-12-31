package canari_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p109-canari"
)

func Example() {
	steps := []uint32{1, 5, 25, 50, 100}
	base := canari.Stats{Requests: 90000, Errors: 270, P99ms: 180}
	measured := map[uint32]canari.Stats{ // mesures de chaque palier
		1:  {Requests: 900, Errors: 3, P99ms: 182},
		5:  {Requests: 4500, Errors: 14, P99ms: 185},
		25: {Requests: 22000, Errors: 530, P99ms: 190},
	}
	for _, p := range steps {
		if err := canari.Judge(base, measured[p], 0.005, 1.2); err != nil {
			fmt.Printf("palier %d %% : arrêt, %v ; retour à 0 %%\n", p, err)
			break
		}
		fmt.Printf("palier %d %% : sain\n", p)
	}
	n := 0
	for i := range 10000 {
		if canari.InCanary(fmt.Sprintf("client-%d", i), 5) {
			n++
		}
	}
	fmt.Printf("clients dans le canari à 5 %% : %d sur 10000\n", n)
	// Output:
	// palier 1 % : sain
	// palier 5 % : sain
	// palier 25 % : arrêt, erreurs 2.4 % contre 0.3 % ; retour à 0 %
	// clients dans le canari à 5 % : 503 sur 10000
}
