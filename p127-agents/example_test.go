package agents_test

import (
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p127-agents"
)

func Example() {
	tries := 0
	sup := agents.Supervisor{
		MaxSteps: 6,
		Log:      func(s string) { fmt.Println(s) },
		Agents: map[string]agents.Agent{
			"billetterie": func(string, map[string]string) (string, error) {
				return "1 240 acheteurs", nil
			},
			"rédaction": func(_ string, st map[string]string) (string, error) {
				tries++
				if tries == 1 {
					return "", errors.New("délai dépassé")
				}
				return "courriel prêt pour " + st["billetterie"], nil
			},
		},
	}
	plan := []agents.Step{
		{Agent: "billetterie", Task: "lister les acheteurs du 14"},
		{Agent: "rédaction", Task: "rédiger l'annonce du report"},
		{Agent: "envoi", Task: "envoyer 1 240 courriels",
			Irreversible: true},
		{Agent: "paiement", Task: "ouvrir les remboursements",
			Irreversible: true},
	}
	_, stopped, err := sup.Run(plan)
	fmt.Println("arrêt à l'étape", stopped+1, ":", err)
	// Output:
	// 1. lister les acheteurs du 14 (billetterie) : 1 240 acheteurs
	// 2. rédiger l'annonce du report (rédaction) : courriel prêt pour 1 240 acheteurs
	// 3. envoyer 1 240 courriels : en attente de validation
	// arrêt à l'étape 3 : validation humaine requise
}
