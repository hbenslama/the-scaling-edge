package pubsub

import (
	"errors"
	"testing"
)

func TestFanOutAndFilter(t *testing.T) {
	b := NewBroker()
	tickets := b.Subscribe("orders", "tickets", 10, nil)
	refunds := b.Subscribe("orders", "accounting", 10,
		func(e Event) bool { return e.Type == "order.refunded" })
	b.Publish(Event{"orders", "order.paid", "ord-1"})
	b.Publish(Event{"orders", "order.refunded", "ord-2"})
	if len(tickets.C) != 2 || len(refunds.C) != 1 {
		t.Fatal(len(tickets.C), len(refunds.C))
	}
	if e := <-refunds.C; e.Data != "ord-2" {
		t.Fatal(e)
	}
}

func TestSlowSubscriberDoesNotBlock(t *testing.T) {
	b := NewBroker()
	slow := b.Subscribe("orders", "crm", 1, nil)
	fast := b.Subscribe("orders", "tickets", 10, nil)
	b.Publish(Event{Topic: "orders", Data: "1"})
	err := b.Publish(Event{Topic: "orders", Data: "2"})
	var lag LagError
	if !errors.As(err, &lag) || lag.Late[0] != "crm" {
		t.Fatal(err)
	}
	if len(fast.C) != 2 || len(slow.C) != 1 {
		t.Fatal(len(fast.C), len(slow.C))
	}
}

func TestOtherTopic(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders", "x", 1, nil)
	b.Publish(Event{Topic: "events"})
	if len(s.C) != 0 {
		t.Fatal("leak between topics")
	}
}
