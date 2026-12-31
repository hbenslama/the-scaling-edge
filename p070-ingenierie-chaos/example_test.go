package chaos_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p070-ingenierie-chaos"
)

// shop simule le taux de succès des commandes selon la panne injectée.
type shop struct {
	recosDown, fallback bool
}

func (s *shop) success() float64 {
	if s.recosDown && !s.fallback {
		return 0.62 // la page du concert renvoie 500
	}
	return 0.995
}

func Example() {
	for _, fb := range []bool{true, false} {
		s := &shop{fallback: fb}
		e := chaos.Experiment{
			Name: "recommandations coupées", Expect: 0.99, AbortAt: 0.9,
			Measure:  s.success,
			Inject:   func() { s.recosDown = true },
			Rollback: func() { s.recosDown = false },
			Rounds:   5,
		}
		fmt.Println("repli", fb, ":", e.Run(), "| rétabli :", !s.recosDown)
	}
	// Output:
	// repli true : hypothèse tenue : 99,5 % au pire | rétabli : true
	// repli false : arrêtée : 62,0 % de succès | rétabli : true
}
