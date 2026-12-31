// Package choreo implémente le pattern P038 Saga chorégraphiée du livre
// The Scaling Edge : pas de chef d'orchestre ; chaque service réagit aux
// événements des autres et publie les siens, compensations comprises.
// Code compagnon testé : go test -race ./...
package choreo

// Event : un fait publié sur le bus.
type Event struct {
	Type  string
	Order string
}

// Bus distribue chaque événement aux services abonnés à son type.
type Bus struct {
	subs  map[string][]func(Event)
	queue []Event
	Trace []string // pour voir le flux, invisible dans le code
}

func NewBus() *Bus { return &Bus{subs: map[string][]func(Event){}} }

func (b *Bus) On(typ string, h func(Event)) {
	b.subs[typ] = append(b.subs[typ], h)
}

func (b *Bus) Publish(e Event) { b.queue = append(b.queue, e) }

// Drain livre les événements jusqu'à ce que plus rien ne se passe.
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

// Wire branche les trois services de l'achat ; aucun ne connaît le flux.
func Wire(b *Bus, cardOK func(order string) bool) {
	// Places : réserve à la commande, libère si le paiement échoue.
	b.On("order.placed", func(e Event) {
		b.Publish(Event{"seats.reserved", e.Order})
	})
	b.On("payment.failed", func(e Event) {
		b.Publish(Event{"seats.released", e.Order}) // ① compensation
	})
	// Paiement : réagit aux places réservées.
	b.On("seats.reserved", func(e Event) {
		if cardOK(e.Order) {
			b.Publish(Event{"payment.succeeded", e.Order})
		} else {
			b.Publish(Event{"payment.failed", e.Order}) // ② échec publié
		}
	})
	// Billets : réagit au paiement réussi.
	b.On("payment.succeeded", func(e Event) {
		b.Publish(Event{"tickets.issued", e.Order})
	})
}
