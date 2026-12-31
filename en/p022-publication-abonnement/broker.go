// Package pubsub implements the P022 Publish-Subscribe pattern from the
// book The Scaling Edge: each subscription receives its own copy of every
// event, in its own queue, at its own pace.
// Tested companion code: go test -race ./...
package pubsub

import (
	"fmt"
	"sync"
)

type Event struct {
	Topic string
	Type  string // "order.paid", "order.refunded"...
	Data  string
}

// Subscription: a private queue and an optional filter.
type Subscription struct {
	Name   string
	C      chan Event
	filter func(Event) bool
}

type Broker struct {
	mu   sync.RWMutex
	subs map[string][]*Subscription
}

func NewBroker() *Broker {
	return &Broker{subs: map[string][]*Subscription{}}
}

// Subscribe creates a durable subscription with a queue of size buffer.
func (b *Broker) Subscribe(topic, name string, buffer int,
	filter func(Event) bool) *Subscription {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := &Subscription{Name: name, C: make(chan Event, buffer),
		filter: filter}
	b.subs[topic] = append(b.subs[topic], s)
	return s
}

// LagError lists the subscriptions whose queue is full.
type LagError struct{ Late []string }

func (e LagError) Error() string {
	return fmt.Sprintf("lagging: %v", e.Late)
}

// Publish copies the event into each matching subscription, never
// waiting for a slow subscriber.
func (b *Broker) Publish(e Event) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	var late []string
	for _, s := range b.subs[e.Topic] { // ① who listens? does not matter
		if s.filter != nil && !s.filter(e) {
			continue // ② each subscriber picks what it gets
		}
		select {
		case s.C <- e: // ③ one copy per subscription
		default:
			late = append(late, s.Name) // ④ a slow one blocks nobody
		}
	}
	if late != nil {
		return LagError{late}
	}
	return nil
}
