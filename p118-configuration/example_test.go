package configuration_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p118-configuration"
)

func Example() {
	var live configuration.Live
	for _, c := range []configuration.Config{
		{Version: 7, TimeoutMs: 300},
		{Version: 8, TimeoutMs: -5},                 // faute de frappe
		{Version: 9, TimeoutMs: 300, PromoOn: true}, // vente flash
	} {
		if err := live.Apply(c); err != nil {
			fmt.Println(err)
		}
		fmt.Printf("en service : %+v\n", live.Get())
	}
	// Output:
	// en service : {Version:7 TimeoutMs:300 PromoOn:false}
	// version 8 refusée : timeout -5 ms hors de [50, 10000]
	// en service : {Version:7 TimeoutMs:300 PromoOn:false}
	// en service : {Version:9 TimeoutMs:300 PromoOn:true}
}
