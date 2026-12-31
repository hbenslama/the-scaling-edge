package slo_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p114-slo"
)

func Example() {
	s := slo.SLO{Target: 0.999, Days: 30}
	good, total := 25_989_600, 26_000_000 // 30 days of purchases
	rem := s.Remaining(good, total)
	fmt.Printf("budget left: %.0f%%\n", 100*rem)
	fmt.Println(slo.Policy(rem))

	// Friday 8:10 p.m.: 2% errors for 40 minutes.
	long := []slo.Window{{117_600, 120_000}, {990_000, 991_000},
		{9_000_000, 9_004_000}}
	short := []slo.Window{{9_800, 10_000}, {165_000, 165_100},
		{960_000, 960_200}}
	if who, ok := s.Evaluate(long, short); ok {
		fmt.Println("alert", who)
	}
	fmt.Println("after the incident:", slo.Policy(s.Remaining(
		good-30_000, total)))
	// Output:
	// budget left: 60%
	// normal: keep shipping
	// alert page: 1h and 5m
	// after the incident: freeze: only reliability fixes ship
}
