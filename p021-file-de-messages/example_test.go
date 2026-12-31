package queue_test

import (
	"context"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p021-file-de-messages"
)

func Example() {
	q := queue.New(30 * time.Second)

	// Côté commande : on dépose et on répond au client tout de suite.
	q.Send("cmd-81", []byte(`{"order":"cmd-81","email":"a@b.fr"}`))
	fmt.Println("commande confirmée, messages en attente :", q.Len())

	// Côté envoi des billets, plus tard, à son rythme.
	m, _ := q.Receive(context.Background())
	fmt.Println("traitement de", m.ID, "tentative", m.Attempts)
	q.Ack(m.ID) // seulement une fois l'e-mail parti
	fmt.Println("messages en attente :", q.Len())
	// Output:
	// commande confirmée, messages en attente : 1
	// traitement de cmd-81 tentative 1
	// messages en attente : 0
}
