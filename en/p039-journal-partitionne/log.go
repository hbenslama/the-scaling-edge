// Package plog implements the P039 Partitioned Event Log pattern from the
// book The Scaling Edge: an append-only log, split into partitions by key;
// each group of readers has its own position.
// Tested companion code: go test -race ./...
package plog

import (
	"hash/fnv"
	"sync"
)

type Record struct {
	Key, Value string
	Offset     int
}

// Log: N partitions; order is guaranteed within a partition.
type Log struct {
	mu    sync.RWMutex
	parts [][]Record
	group map[string][]int // group -> position per partition
}

func New(partitions int) *Log {
	return &Log{parts: make([][]Record, partitions),
		group: map[string][]int{}}
}

// Partition: same key, same partition, so order is kept per key.
func (l *Log) Partition(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() % uint32(len(l.parts))) // ①
}

func (l *Log) Append(key, value string) (int, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.Partition(key)
	off := len(l.parts[p])
	l.parts[p] = append(l.parts[p], Record{key, value, off}) // ② append-only
	return p, off
}

// Poll reads up to max records from partition p for a group,
// erasing nothing: another group will read the same ones.
func (l *Log) Poll(group string, p, max int) []Record {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.group[group] == nil {
		l.group[group] = make([]int, len(l.parts))
	}
	from := l.group[group][p]
	to := min(from+max, len(l.parts[p]))
	out := append([]Record(nil), l.parts[p][from:to]...)
	l.group[group][p] = to // ③ offset committed per group
	return out
}

// Seek repositions a group: replaying means moving the offset back.
func (l *Log) Seek(group string, p, offset int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.group[group] == nil {
		l.group[group] = make([]int, len(l.parts))
	}
	l.group[group][p] = offset // ④
}
