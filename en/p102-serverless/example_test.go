package serverless_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p102-serverless"
)

func Example() {
	p := serverless.Prices{
		PerMillionRequests: 0.20, PerGBSecond: 0.0000166667,
		ServerPerMonth: 30, ServersForHA: 2,
	}
	for _, req := range []float64{2e6, 200e6} {
		fn, srv := serverless.Monthly(p, req, 200, 0.5)
		fmt.Printf("%.0f M requests: functions $%.2f, servers $%.2f\n",
			req/1e6, fn, srv)
	}
	fmt.Printf("break-even around %.0f M requests per month\n",
		serverless.BreakEven(p, 200, 0.5)/1e6)
	// Output:
	// 2 M requests: functions $3.73, servers $60.00
	// 200 M requests: functions $373.33, servers $60.00
	// break-even around 32 M requests per month
}
