package dlq_test

import (
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p029-messages-en-echec"
)

func Example() {
	names := map[dlq.Outcome]string{dlq.Done: "acknowledged",
		dlq.Retry: "retried", dlq.DeadLetter: "set aside"}
	smtp := errors.New("SMTP server unavailable")
	bad := dlq.Permanent{Err: errors.New("empty email address")}

	for _, c := range []struct {
		msg      string
		err      error
		attempts int
	}{
		{"ticket ord-81", nil, 1},
		{"ticket ord-82", smtp, 2},
		{"ticket ord-83", smtp, 5},
		{"ticket ord-84", bad, 1},
	} {
		fmt.Println(c.msg, ":", names[dlq.Decide(c.err, c.attempts, 5)])
	}
	// Output:
	// ticket ord-81 : acknowledged
	// ticket ord-82 : retried
	// ticket ord-83 : set aside
	// ticket ord-84 : set aside
}
