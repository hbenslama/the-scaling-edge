package slo_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p114-slo"
)

func Example() {
	s := slo.SLO{Target: 0.999, Days: 30}
	good, total := 25_989_600, 26_000_000 // 30 jours d'achats
	rem := s.Remaining(good, total)
	fmt.Printf("budget restant : %.0f %%\n", 100*rem)
	fmt.Println(slo.Policy(rem))

	// Vendredi 20 h 10 : 2 % d'erreurs depuis 40 minutes.
	long := []slo.Window{{117_600, 120_000}, {990_000, 991_000},
		{9_000_000, 9_004_000}}
	short := []slo.Window{{9_800, 10_000}, {165_000, 165_100},
		{960_000, 960_200}}
	if who, ok := s.Evaluate(long, short); ok {
		fmt.Println("alerte", who)
	}
	fmt.Println("après l'incident :", slo.Policy(s.Remaining(
		good-30_000, total)))
	// Output:
	// budget restant : 60 %
	// normal : on livre
	// alerte page : 1 h et 5 min
	// après l'incident : gel : seuls les correctifs de fiabilité partent
}
