package audit_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p090-journal-audit"
)

func Example() {
	var l audit.Log
	l.Append("agent-17", "remboursement cmd-81, 90 €")
	l.Append("agent-17", "export de 2 000 clients")
	l.Append("admin-2", "changement de rôle de agent-17")
	fmt.Println("intact :", l.Verify())

	// L'agent tente d'effacer sa trace.
	l.Entries[1].Action = "consultation d'une fiche"
	fmt.Println("altérée à l'entrée :", l.Verify())
	// Output:
	// intact : -1
	// altérée à l'entrée : 1
}
