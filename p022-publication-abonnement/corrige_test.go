package pubsub

import (
	"slices"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P022. Énoncé et explication :
// corriges/, à la racine du dépôt.

// inbox : la file d'un abonné, avec acquittement (le contrat de P021 en réduction).
type inbox struct {
	visibility time.Duration
	items      []*pending
}

type pending struct {
	ev     Event
	hidden time.Time
}

func (q *inbox) receive(now time.Time) *pending {
	for _, p := range q.items {
		if !now.Before(p.hidden) {
			p.hidden = now.Add(q.visibility)
			return p
		}
	}
	return nil
}

func (q *inbox) ack(done *pending) {
	q.items = slices.DeleteFunc(q.items, func(p *pending) bool { return p == done })
}

// Durable : publier écrit dans la file de chaque abonné.
type Durable map[string]*inbox

func (d Durable) Publish(e Event) {
	for _, q := range d {
		q.items = append(q.items, &pending{ev: e})
	}
}

func TestEachSubscriberHasItsOwnQueue(t *testing.T) {
	now := time.Unix(0, 0)
	d := Durable{"crm": {visibility: time.Minute}, "mail": {visibility: time.Minute}}
	d.Publish(Event{Topic: "orders", Type: "order.paid", Data: "ord-1"})
	mail := d["mail"].receive(now)
	d["mail"].ack(mail)
	if len(d["mail"].items) != 0 || len(d["crm"].items) != 1 {
		t.Fatal("l'acquittement d'un abonné ne concerne que sa file")
	}
	d["crm"].receive(now) // le CRM tombe avant d'acquitter
	if d["crm"].receive(now.Add(30*time.Second)) != nil {
		t.Fatal("encore caché")
	}
	if p := d["crm"].receive(now.Add(61 * time.Second)); p == nil || p.ev.Data != "ord-1" {
		t.Fatal("doit être relivré")
	}
}
