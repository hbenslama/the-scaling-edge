package drplan_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p076-rpo-rto"
)

func Example() {
	services := []struct {
		name     string
		rpo, rto time.Duration
	}{
		{"orders", time.Minute, 15 * time.Minute},
		{"catalog", time.Hour, 2 * time.Hour},
		{"recommendations", 24 * time.Hour, 24 * time.Hour},
	}
	for _, s := range services {
		st, _ := drplan.Choose(s.rpo, s.rto)
		fmt.Println(s.name, ":", st.Name)
	}
	fmt.Println("orders drill passed:",
		drplan.Drill(15*time.Minute, 23*time.Minute))
	// Output:
	// orders : warm standby
	// catalog : pilot light
	// recommendations : backup and restore
	// orders drill passed: false
}
