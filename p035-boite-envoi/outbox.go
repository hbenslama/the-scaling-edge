// Package outbox implémente le pattern P035 Boîte d'envoi transactionnelle
// du livre The Scaling Edge : la commande et l'événement sont écrits dans
// la même transaction ; un relais publie ensuite la boîte d'envoi.
// Code compagnon testé : go test -race ./...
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

// DB simule une base transactionnelle : tout ou rien.
type DB struct {
	mu     sync.Mutex
	orders map[string]string
	outbox []Row
	seq    int
}

func NewDB() *DB { return &DB{orders: map[string]string{}} }

// Tx : ce qu'une transaction peut écrire.
type Tx struct {
	orders map[string]string
	outbox []Row
}

func (t *Tx) SaveOrder(id, status string) { t.orders[id] = status }

// Emit écrit l'événement dans la boîte, pas dans le broker.
func (t *Tx) Emit(topic, payload string) {
	t.outbox = append(t.outbox, Row{Topic: topic, Payload: payload})
}

// InTx applique fn entièrement, ou rien du tout.
func (db *DB) InTx(fn func(*Tx) error) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	tx := &Tx{orders: map[string]string{}}
	if err := fn(tx); err != nil {
		return err // ① rien n'est écrit : ni commande, ni événement
	}
	for k, v := range tx.orders {
		db.orders[k] = v
	}
	for _, r := range tx.outbox {
		db.seq++
		r.Seq = db.seq // ② ordre de la boîte = ordre des commits
		db.outbox = append(db.outbox, r)
	}
	return nil
}

var ErrBroker = errors.New("outbox: broker indisponible")

// Relay publie les lignes non publiées, dans l'ordre, puis les marque.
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
			return n, err // ③ on s'arrête : l'ordre est préservé
		}
		db.mu.Lock()
		db.outbox[r.Seq-1].Published = true // ④ après la publication
		db.mu.Unlock()
		n++
	}
	return n, nil
}
