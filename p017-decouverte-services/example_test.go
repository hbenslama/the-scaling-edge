package discovery_test

import (
	"errors"
	"fmt"
	"time"

	d "github.com/hbenslama/the-scaling-edge/p017-decouverte-services"
)

func Example() {
	reg := d.NewRegistry(30 * time.Second)
	reg.Heartbeat("orders", "10.0.3.17:8080")  // instance démarrée
	reg.Heartbeat("orders", "10.0.4.22:8080")  // mise à l'échelle
	reg.Deregister("orders", "10.0.3.17:8080") // arrêt propre

	up := true
	c := &d.Client{Lookup: func(s string) ([]string, error) {
		if !up {
			return nil, errors.New("registre en panne")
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
