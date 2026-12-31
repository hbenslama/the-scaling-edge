package queue

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAtLeastOnce(t *testing.T) {
	now := time.Unix(0, 0)
	q := New(30 * time.Second)
	q.now = func() time.Time { return now }
	q.Send("m1", []byte("e-mail billet"))
	m, err := q.Receive(context.Background())
	if err != nil || m.Attempts != 1 {
		t.Fatal(m, err)
	}
	if _, err := q.Receive(context.Background()); !errors.Is(err, ErrEmpty) {
		t.Fatal("message visible pendant son traitement")
	}
	now = now.Add(31 * time.Second) // le consommateur est mort sans Ack
	m, err = q.Receive(context.Background())
	if err != nil || m.Attempts != 2 {
		t.Fatal("pas de nouvelle livraison", m, err)
	}
	q.Ack("m1")
	if q.Len() != 0 {
		t.Fatal(q.Len())
	}
}

func TestOrderOfVisible(t *testing.T) {
	q := New(time.Minute)
	q.Send("a", nil)
	q.Send("b", nil)
	a, _ := q.Receive(context.Background())
	b, _ := q.Receive(context.Background())
	if a.ID != "a" || b.ID != "b" {
		t.Fatal(a.ID, b.ID)
	}
}
