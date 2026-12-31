package shed_test

import (
	"fmt"

	shed "github.com/hbenslama/the-scaling-edge/en/p019-regulation-delestage"
)

func Example() {
	// One instance holds 10 requests; 20% are reserved for payment.
	s := &shed.Shedder{Max: 10, Reserve: 0.2}
	browse, buy := 0, 0
	for range 12 { // peak: 12 page views arrive at the same time
		if _, ok := s.Admit(false); ok {
			browse++
		}
	}
	for range 3 { // then 3 payments
		if _, ok := s.Admit(true); ok {
			buy++
		}
	}
	fmt.Printf("page views admitted %d/12, payments admitted %d/3\n",
		browse, buy)
	// Output: page views admitted 8/12, payments admitted 2/3
}
