package discovery_test

import (
	"errors"
	"fmt"
	"time"

	d "github.com/hbenslama/the-scaling-edge/en/p017-decouverte-services"
)

func Example() {
	reg := d.NewRegistry(30 * time.Second)
	reg.Heartbeat("orders", "10.0.3.17:8080")  // instance started
	reg.Heartbeat("orders", "10.0.4.22:8080")  // scaling out
	reg.Deregister("orders", "10.0.3.17:8080") // graceful shutdown

	up := true
	c := &d.Client{Lookup: func(s string) ([]string, error) {
		if !up {
			return nil, errors.New("registry down")
		}
		return reg.Lookup(s), nil
	}}
	fmt.Println(c.Instances("orders"))
	up = false
	fmt.Println(c.Instances("orders"))
	// Output:
	// [10.0.4.22:8080] <nil>
	// [10.0.4.22:8080] <nil>
}
