package configuration_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p118-configuration"
)

func Example() {
	var live configuration.Live
	for _, c := range []configuration.Config{
		{Version: 7, TimeoutMs: 300},
		{Version: 8, TimeoutMs: -5},                 // typo
		{Version: 9, TimeoutMs: 300, PromoOn: true}, // flash sale
	} {
		if err := live.Apply(c); err != nil {
			fmt.Println(err)
		}
		fmt.Printf("in service: %+v\n", live.Get())
	}
	// Output:
	// in service: {Version:7 TimeoutMs:300 PromoOn:false}
	// version 8 rejected: timeout -5 ms outside [50, 10000]
	// in service: {Version:7 TimeoutMs:300 PromoOn:false}
	// in service: {Version:9 TimeoutMs:300 PromoOn:true}
}
