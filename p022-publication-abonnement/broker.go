// Package pubsub implémente le pattern P022 Publication et abonnement du
// livre The Scaling Edge : chaque abonnement reçoit sa propre copie de
// chaque événement, dans sa propre file, à son propre rythme.
// Code compagnon testé : go test -race ./...
package pubsub

import (
	"fmt"
	"sync"
)

type Event struct {
	Topic string
	Type  string // « order.paid », « order.refunded »...
	Data  string
}

// Subscription : une file privée et un filtre facultatif.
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

// Subscribe crée un abonnement durable avec une file de taille buffer.
func (b *Broker) Subscribe(topic, name string, buffer int,
	filter func(Event) bool) *Subscription {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := &Subscription{Name: name, C: make(chan Event, buffer),
		filter: filter}
	b.subs[topic] = append(b.subs[topic], s)
	return s
}

// LagError liste les abonnements dont la file est pleine.
type LagError struct{ Late []string }

func (e LagError) Error() string {
	return fmt.Sprintf("en retard : %v", e.Late)
}

// Publish copie l'événement dans chaque abonnement concerné, sans jamais
// attendre un abonné lent.
func (b *Broker) Publish(e Event) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	var late []string
	for _, s := range b.subs[e.Topic] { // ① qui écoute ? peu importe
		if s.filter != nil && !s.filter(e) {
			continue // ② chaque abonné choisit ce qu'il reçoit
		}
		select {
		case s.C <- e: // ③ une copie par abonnement
		default:
			late = append(late, s.Name) // ④ un lent ne bloque personne
		}
	}
	if late != nil {
		return LagError{late}
	}
	return nil
}
