package evaluation_test

import (
	"fmt"
	"strings"

	"github.com/hbenslama/the-scaling-edge/p129-evaluation"
)

func Example() {
	cases := []evaluation.Case{
		{Question: "Concert reporté : remboursement ?",
			MustHave: []string{"trente jours", "[1]"},
			MustNot:  []string{"90 jours"}, Critical: true},
		{Question: "Heure d'ouverture des portes ?",
			MustHave: []string{"une heure avant"}},
		{Question: "Places pour fauteuil roulant ?",
			MustHave: []string{"réservation"}},
		{Question: "Quel temps fera-t-il samedi ?",
			MustHave: []string{"ne sais pas"}},
	}
	v1 := func(q string) string { // prompt en production
		switch {
		case strings.HasPrefix(q, "Concert"):
			return "Oui, dans les trente jours suivant l'annonce [1]."
		case strings.HasPrefix(q, "Heure"):
			return "Les portes ouvrent une heure avant le spectacle [1]."
		case strings.HasPrefix(q, "Places"):
			return "Oui, à demander lors de la réservation [1]."
		}
		return "Je ne sais pas, cela sort de mes documents."
	}
	v2 := func(q string) string { // prompt « plus chaleureux »
		if strings.HasPrefix(q, "Concert") {
			return "Bien sûr ! Vous avez 90 jours pour demander."
		}
		return v1(q)
	}
	base, _ := evaluation.Run(cases, v1)
	cand, crit := evaluation.Run(cases, v2)
	fmt.Printf("v1 %.0f %%, v2 %.0f %%\n", 100*base, 100*cand)
	fmt.Println(evaluation.Gate(base, cand, crit, 0.02))
	// Output:
	// v1 100 %, v2 75 %
	// bloqué : cas critique en échec : "Concert reporté : remboursement ?"
}
