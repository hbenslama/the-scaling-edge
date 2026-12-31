package humain_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p128-humain-boucle"
)

func Example() {
	now := time.Date(2026, 11, 7, 9, 0, 0, 0, time.UTC)
	q := &humain.Queue{
		Approvers: map[string]bool{"lea": true, "agent-report": true},
		Run:       func(humain.Action) error { return nil },
		Log:       func(s string) { fmt.Println(s) },
	}
	q.Propose(humain.Action{ID: "a1", By: "agent-report",
		What: "lire la liste des acheteurs", Risk: 0})
	q.Propose(humain.Action{ID: "a2", By: "agent-report",
		What: "envoyer 1 240 courriels", Risk: 2,
		Expires: now.Add(2 * time.Hour)})
	fmt.Println(q.Approve("a2", "agent-report", now))
	fmt.Println(q.Approve("a2", "lea", now.Add(3*time.Hour)))
	fmt.Println(q.Approve("a2", "lea", now.Add(30*time.Minute)))
	fmt.Println(q.Approve("a2", "lea", now.Add(31*time.Minute)))
	// Output:
	// a1 : exécutée, sans validation
	// a2 : en attente, « envoyer 1 240 courriels »
	// le demandeur ne peut pas valider
	// action expirée, à reproposer
	// a2 : exécutée, validée par lea
	// <nil>
	// déjà exécutée
}
