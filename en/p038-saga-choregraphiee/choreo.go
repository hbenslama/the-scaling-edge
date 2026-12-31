// Package choreo implements the P038 Choreographed Saga pattern from the
// book The Scaling Edge: no conductor; each service reacts to the events
// of the others and publishes its own, compensations included.
// Tested companion code: go test -race ./...
package choreo

// Event: a fact published on the bus.
type Event struct {
	Type  string
	Order string
}

// Bus delivers each event to the services subscribed to its type.
type Bus struct {
	subs  map[string][]func(Event)
	queue []Event
	Trace []string // to see the flow, invisible in the code
}

func NewBus() *Bus { return &Bus{subs: map[string][]func(Event){}} }

func (b *Bus) On(typ string, h func(Event)) {
	b.subs[typ] = append(b.subs[typ], h)
}

func (b *Bus) Publish(e Event) { b.queue = append(b.queue, e) }

// Drain delivers events until nothing happens anymore.
func (b *Bus) Drain() {
	for len(b.queue) > 0 {
		e := b.queue[0]
		b.queue = b.queue[1:]
		b.Trace = append(b.Trace, e.Type)
		for _, h := range b.subs[e.Type] {
			h(e)
		}
	}
}

// Wire connects the three purchase services; none knows the flow.
func Wire(b *Bus, cardOK func(order string) bool) {
	// Seats: reserve on order, release if payment fails.
	b.On("order.placed", func(e Event) {
		b.Publish(Event{"seats.reserved", e.Order})
	})
	b.On("payment.failed", func(e Event) {
		b.Publish(Event{"seats.released", e.Order}) // ① compensation
	})
	// Payment: reacts to reserved seats.
	b.On("seats.reserved", func(e Event) {
		if cardOK(e.Order) {
			b.Publish(Event{"payment.succeeded", e.Order})
		} else {
			b.Publish(Event{"payment.failed", e.Order}) // ② failure published
		}
	})
	// Tickets: react to a successful payment.
	b.On("payment.succeeded", func(e Event) {
		b.Publish(Event{"tickets.issued", e.Order})
	})
}
