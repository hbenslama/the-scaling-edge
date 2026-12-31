// Package queue implémente le pattern P021 File de messages du livre
// The Scaling Edge : une file en mémoire qui reproduit le contrat des
// files gérées (SQS, Service Bus) : réception, délai d'invisibilité,
// acquittement et nouvelle livraison. Code compagnon testé : go test -race
package queue

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Message struct {
	ID       string
	Body     []byte
	Attempts int
}

type entry struct {
	msg       Message
	invisible time.Time // caché jusqu'à cette date
}

// Queue : livraison au moins une fois, comme les files gérées.
type Queue struct {
	Visibility time.Duration
	mu         sync.Mutex
	items      []*entry
	now        func() time.Time
}

func New(visibility time.Duration) *Queue {
	return &Queue{Visibility: visibility, now: time.Now}
}

// Send dépose un message et rend la main tout de suite.
func (q *Queue) Send(id string, body []byte) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, &entry{msg: Message{ID: id, Body: body}})
}

var ErrEmpty = errors.New("queue: aucun message visible")

// Receive prend le premier message visible et le cache le temps
// de le traiter ; sans Ack, il réapparaîtra.
func (q *Queue) Receive(ctx context.Context) (Message, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	for _, e := range q.items {
		if now.Before(e.invisible) {
			continue // ① un autre consommateur le traite
		}
		e.invisible = now.Add(q.Visibility) // ② caché, pas retiré
		e.msg.Attempts++
		return e.msg, nil
	}
	return Message{}, ErrEmpty
}

// Ack retire définitivement un message traité.
func (q *Queue) Ack(id string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, e := range q.items {
		if e.msg.ID == id {
			q.items = append(q.items[:i], q.items[i+1:]...) // ③
			return
		}
	}
}

// Len compte les messages en attente, visibles ou non.
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}
