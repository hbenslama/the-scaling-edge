package dlq_test

import (
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p029-messages-en-echec"
)

func Example() {
	names := map[dlq.Outcome]string{dlq.Done: "acquitté",
		dlq.Retry: "réessayé", dlq.DeadLetter: "mis de côté"}
	smtp := errors.New("serveur SMTP indisponible")
	bad := dlq.Permanent{Err: errors.New("adresse e-mail vide")}

	for _, c := range []struct {
		msg      string
		err      error
		attempts int
	}{
		{"billet cmd-81", nil, 1},
		{"billet cmd-82", smtp, 2},
		{"billet cmd-83", smtp, 5},
		{"billet cmd-84", bad, 1},
	} {
		fmt.Println(c.msg, ":", names[dlq.Decide(c.err, c.attempts, 5)])
	}
	// Output:
	// billet cmd-81 : acquitté
	// billet cmd-82 : réessayé
	// billet cmd-83 : mis de côté
	// billet cmd-84 : mis de côté
}
