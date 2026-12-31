package serverless_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p102-serverless"
)

func Example() {
	p := serverless.Prices{
		PerMillionRequests: 0.20, PerGBSecond: 0.0000166667,
		ServerPerMonth: 30, ServersForHA: 2,
	}
	for _, req := range []float64{2e6, 200e6} {
		fn, srv := serverless.Monthly(p, req, 200, 0.5)
		fmt.Printf("%.0f M requêtes : fonctions %.2f $, serveurs %.2f $\n",
			req/1e6, fn, srv)
	}
	fmt.Printf("équilibre vers %.0f M requêtes par mois\n",
		serverless.BreakEven(p, 200, 0.5)/1e6)
	// Output:
	// 2 M requêtes : fonctions 3.73 $, serveurs 60.00 $
	// 200 M requêtes : fonctions 373.33 $, serveurs 60.00 $
	// équilibre vers 32 M requêtes par mois
}
