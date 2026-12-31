package geode_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p074-geode"
)

func Example() {
	ms := time.Millisecond
	fromMontreal := []geode.Geode{
		{Region: "ca-central-1", Healthy: true, RTT: 12 * ms},
		{Region: "us-east-1", Healthy: true, RTT: 30 * ms},
		{Region: "eu-west-3", Healthy: true, RTT: 85 * ms},
	}
	r, _ := geode.Pick(fromMontreal)
	fmt.Println("Montréal :", r)
	fromMontreal[0].Healthy = false
	r, _ = geode.Pick(fromMontreal)
	fmt.Println("ca-central-1 en panne :", r)
	// Output:
	// Montréal : ca-central-1
	// ca-central-1 en panne : us-east-1
}
