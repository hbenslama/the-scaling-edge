package queue

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P021. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Extend repousse l'échéance d'un message encore détenu ; attempt est le numéro de
// livraison reçu, ce qui écarte un consommateur dont le message a été relivré.
func (q *Queue) Extend(id string, attempt int, d time.Duration) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	for _, e := range q.items {
		if e.msg.ID == id && e.msg.Attempts == attempt && now.Before(e.invisible) {
			e.invisible = now.Add(d)
			return true
		}
	}
	return false
}

func TestExtendKeepsALongJobHidden(t *testing.T) {
	now := time.Unix(0, 0)
	q := New(30 * time.Second)
	q.now = func() time.Time { return now }
	q.Send("m1", nil)
	m, _ := q.Receive(context.Background())
	for range 3 { // 75 s de traitement, prolongé toutes les 25 s
		now = now.Add(25 * time.Second)
		if !q.Extend(m.ID, m.Attempts, 30*time.Second) {
			t.Fatal("prolongation refusée")
		}
		if _, err := q.Receive(context.Background()); !errors.Is(err, ErrEmpty) {
			t.Fatal("le message est visible pendant son traitement")
		}
	}
	now = now.Add(31 * time.Second)
	if q.Extend(m.ID, m.Attempts, time.Minute) {
		t.Fatal("échéance dépassée : trop tard pour prolonger")
	}
	if again, err := q.Receive(context.Background()); err != nil || again.Attempts != 2 {
		t.Fatalf("%+v %v", again, err)
	}
}
