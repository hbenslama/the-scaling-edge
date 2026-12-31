package queue_test

import (
	"context"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p021-file-de-messages"
)

func Example() {
	q := queue.New(30 * time.Second)

	// Order side: drop the message and answer the client right away.
	q.Send("ord-81", []byte(`{"order":"ord-81","email":"a@b.fr"}`))
	fmt.Println("order confirmed, messages waiting:", q.Len())

	// Ticket sending side, later, at its own pace.
	m, _ := q.Receive(context.Background())
	fmt.Println("processing", m.ID, "attempt", m.Attempts)
	q.Ack(m.ID) // only once the email has been sent
	fmt.Println("messages en wait:", q.Len())
	// Output:
	// order confirmed, messages waiting: 1
	// processing ord-81 attempt 1
	// messages en wait: 0
}
