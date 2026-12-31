// Package pitr implements the P075 Tested Backups and Point-in-Time
// Recovery pattern from the book The Scaling Edge: a snapshot plus the
// write log make it possible to go back to the second before the mistake.
// Tested companion code: go test -race ./...
package pitr

import (
	"errors"
	"maps"
	"time"
)

// Entry: one write in the log (PostgreSQL's WAL, the binlog).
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

var ErrTooEarly = errors.New("point in time earlier than the snapshot")

// RestoreAt replays the log onto the snapshot up to t inclusive.
func RestoreAt(s Snapshot, log []Entry, t time.Time) (map[string]string,
	error) {
	if t.Before(s.At) {
		return nil, ErrTooEarly // ① an older snapshot is needed
	}
	db := maps.Clone(s.Data) // ② restore alongside, never in place
	for _, e := range log {
		if e.At.Before(s.At) || e.At.After(t) {
			continue // ③ neither before the snapshot nor after the target
		}
		if e.Delete {
			delete(db, e.Key)
		} else {
			db[e.Key] = e.Val
		}
	}
	return db, nil
}
