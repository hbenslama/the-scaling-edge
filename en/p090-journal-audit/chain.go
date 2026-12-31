// Package audit implements the P090 Immutable Audit Log pattern from the
// book The Scaling Edge: each entry contains the hash of the previous one;
// modifying or removing a line breaks the whole chain that follows.
// Tested companion code: go test -race ./...
package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Entry struct {
	Seq    int
	Actor  string
	Action string
	Prev   string // hash of the previous entry
	Hash   string
}

func digest(e Entry) string {
	s := fmt.Sprintf("%d|%s|%s|%s", e.Seq, e.Actor, e.Action, e.Prev)
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type Log struct {
	Entries []Entry
}

// Append only adds at the end; no method modifies.
func (l *Log) Append(actor, action string) Entry {
	prev := "genesis"
	if n := len(l.Entries); n > 0 {
		prev = l.Entries[n-1].Hash // ① chained to the previous one
	}
	e := Entry{Seq: len(l.Entries), Actor: actor, Action: action, Prev: prev}
	e.Hash = digest(e)
	l.Entries = append(l.Entries, e)
	return e
}

// Verify returns the index of the first altered entry, or -1.
func (l *Log) Verify() int {
	prev := "genesis"
	for i, e := range l.Entries {
		if e.Prev != prev || digest(e) != e.Hash || e.Seq != i {
			return i // ② an edit breaks the chain at that point
		}
		prev = e.Hash
	}
	return -1
}

// Head is published elsewhere (WORM storage): altering the log is no longer enough.
func (l *Log) Head() string {
	if len(l.Entries) == 0 {
		return ""
	}
	return l.Entries[len(l.Entries)-1].Hash // ③ external anchor
}
