// Package pitr implémente le pattern P075 Sauvegardes testées et
// restauration à un instant donné du livre The Scaling Edge : un
// instantané plus le journal des écritures permettent de revenir à la
// seconde qui précède l'erreur.
// Code compagnon testé : go test -race ./...
package pitr

import (
	"errors"
	"maps"
	"time"
)

// Entry : une écriture du journal (le WAL de PostgreSQL, le binlog).
type Entry struct {
	At     time.Time
	Key    string
	Val    string
	Delete bool
}

type Snapshot struct {
	At   time.Time
	Data map[string]string
}

var ErrTooEarly = errors.New("instant antérieur à l'instantané")

// RestoreAt rejoue le journal sur l'instantané jusqu'à t inclus.
func RestoreAt(s Snapshot, log []Entry, t time.Time) (map[string]string,
	error) {
	if t.Before(s.At) {
		return nil, ErrTooEarly // ① il faut un instantané plus ancien
	}
	db := maps.Clone(s.Data) // ② on restaure à côté, jamais en place
	for _, e := range log {
		if e.At.Before(s.At) || e.At.After(t) {
			continue // ③ ni avant l'instantané, ni après l'instant visé
		}
		if e.Delete {
			delete(db, e.Key)
		} else {
			db[e.Key] = e.Val
		}
	}
	return db, nil
}
