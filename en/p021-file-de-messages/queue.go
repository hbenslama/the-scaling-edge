// Package queue implements the P021 Message Queue pattern from the book
// The Scaling Edge: an in-memory queue that reproduces the contract of
// managed queues (SQS, Service Bus): receive, visibility timeout,
// acknowledgment and redelivery.
// Tested companion code: go test -race ./...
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
	invisible time.Time // hidden until this date
}

// Queue: at-least-once delivery, like managed queues.
type Queue struct {
	Visibility time.Duration
	mu         sync.Mutex
	items      []*entry
	now        func() time.Time
}

func New(visibility time.Duration) *Queue {
	return &Queue{Visibility: visibility, now: time.Now}
}

// Send drops a message and returns right away.
func (q *Queue) Send(id string, body []byte) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, &entry{msg: Message{ID: id, Body: body}})
}

var ErrEmpty = errors.New("queue: no visible message")

// Receive takes the first visible message and hides it while it is
// processed; without an Ack, it will reappear.
func (q *Queue) Receive(ctx context.Context) (Message, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	for _, e := range q.items {
		if now.Before(e.invisible) {
			continue // ① another consumer is on it
		}
		e.invisible = now.Add(q.Visibility) // ② hidden, not removed
		e.msg.Attempts++
		return e.msg, nil
	}
	return Message{}, ErrEmpty
}

// Ack permanently removes a processed message.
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

// Len counts waiting messages, visible or not.
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}
