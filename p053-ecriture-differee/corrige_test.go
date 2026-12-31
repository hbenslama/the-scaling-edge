package behind

import (
	"context"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P053. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Run vide le tampon à chaque tic, puis une dernière fois à l'arrêt.
func (c *Counter) Run(ctx context.Context, tick <-chan time.Time) error {
	for {
		select {
		case <-tick:
			c.Flush() // un échec garde le lot : le prochain tic réessaie
		case <-ctx.Done():
			return c.Flush() // le serveur HTTP est déjà arrêté : plus personne n'écrit
		}
	}
}

func TestNothingIsLostOnShutdown(t *testing.T) {
	total, writes := 0, 0
	c := New(1000, func(b map[string]int) error {
		writes++
		for _, n := range b {
			total += n
		}
		return nil
	})
	ctx, stop := context.WithCancel(context.Background())
	tick, done := make(chan time.Time), make(chan error)
	go func() { done <- c.Run(ctx, tick) }()
	c.Add("e1", 3)
	tick <- time.Now()
	tick <- time.Now() // reçu après la fin du premier vidage
	c.Add("e2", 4)
	stop()
	if err := <-done; err != nil || total != 7 || writes != 2 {
		t.Fatalf("%v, total %d, %d écritures", err, total, writes)
	}
}
