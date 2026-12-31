package pubsub

import (
	"slices"
	"testing"
	"time"
)

// Solution to the exercise of entry P022. Statement and explanation:
// solutions/, at the root of the repository.

// inbox : one subscriber's queue, with acknowledgment (a reduced P021 contract).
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

// Durable : publishing writes to every subscriber's queue.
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
		t.Fatal("one subscriber's ack only concerns its own queue")
	}
	d["crm"].receive(now) // the CRM dies before the ack
	if d["crm"].receive(now.Add(30*time.Second)) != nil {
		t.Fatal("still hidden")
	}
	if p := d["crm"].receive(now.Add(61 * time.Second)); p == nil || p.ev.Data != "ord-1" {
		t.Fatal("must be redelivered")
	}
}
