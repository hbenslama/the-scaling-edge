package waf_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p089-waf-ddos"
)

func Example() {
	f := &waf.Firewall{Rate: 100, Burst: 100}
	now := time.Unix(0, 0)

	fmt.Println(f.Check("203.0.113.9", "q=jazz' OR 1=1 --", now))

	passed := 0
	for i := range 5000 { // a bot: 5,000 requests in one second
		at := now.Add(time.Duration(i) * 200 * time.Microsecond)
		if f.Check("198.51.100.7", "q=jazz", at) == "" {
			passed++
		}
	}
	fmt.Println("bot:", passed, "requests let through out of 5000")
	fmt.Printf("normal customer: %q\n", f.Check("192.0.2.44", "q=jazz", now))
	// Output:
	// rule
	// bot: 199 requests let through out of 5000
	// normal customer: ""
}
