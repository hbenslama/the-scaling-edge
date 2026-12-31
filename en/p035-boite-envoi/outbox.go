// Package outbox implements the P035 Transactional Outbox pattern from the
// book The Scaling Edge: the order and the event are written in the same
// transaction; a relay then publishes the outbox.
// Tested companion code: go test -race ./...
package outbox

import (
	"errors"
	"sync"
)

type Row struct {
	Seq       int
	Topic     string
	Payload   string
	Published bool
}

// DB simulates a transactional database: all or nothing.
type DB struct {
	mu     sync.Mutex
	orders map[string]string
	outbox []Row
	seq    int
}

func NewDB() *DB { return &DB{orders: map[string]string{}} }

// Tx: what a transaction can write.
type Tx struct {
	orders map[string]string
	outbox []Row
}

func (t *Tx) SaveOrder(id, status string) { t.orders[id] = status }

// Emit writes the event to the outbox, not to the broker.
func (t *Tx) Emit(topic, payload string) {
	t.outbox = append(t.outbox, Row{Topic: topic, Payload: payload})
}

// InTx applies fn entirely, or not at all.
func (db *DB) InTx(fn func(*Tx) error) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	tx := &Tx{orders: map[string]string{}}
	if err := fn(tx); err != nil {
		return err // ① nothing is written: no order, no event
	}
	for k, v := range tx.orders {
		db.orders[k] = v
	}
	for _, r := range tx.outbox {
		db.seq++
		r.Seq = db.seq // ② outbox order = commit order
		db.outbox = append(db.outbox, r)
	}
	return nil
}

var ErrBroker = errors.New("outbox: broker unavailable")

// Relay publishes unpublished rows, in order, then marks them.
func (db *DB) Relay(publish func(Row) error) (int, error) {
	db.mu.Lock()
	pending := []Row{}
	for _, r := range db.outbox {
		if !r.Published {
			pending = append(pending, r)
		}
	}
	db.mu.Unlock()
	n := 0
	for _, r := range pending {
		if err := publish(r); err != nil {
			return n, err // ③ stop: order is preserved
		}
		db.mu.Lock()
		db.outbox[r.Seq-1].Published = true // ④ after publishing
		db.mu.Unlock()
		n++
	}
	return n, nil
}
