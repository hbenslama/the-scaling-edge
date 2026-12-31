// Package plog implémente le pattern P039 Journal d'événements partitionné
// du livre The Scaling Edge : un journal en ajout seul, découpé en
// partitions par clé ; chaque groupe de lecteurs a sa propre position.
// Code compagnon testé : go test -race ./...
package plog

import (
	"hash/fnv"
	"sync"
)

type Record struct {
	Key, Value string
	Offset     int
}

// Log : N partitions ; l'ordre est garanti à l'intérieur d'une partition.
type Log struct {
	mu    sync.RWMutex
	parts [][]Record
	group map[string][]int // groupe -> position par partition
}

func New(partitions int) *Log {
	return &Log{parts: make([][]Record, partitions),
		group: map[string][]int{}}
}

// Partition : même clé, même partition, donc ordre préservé par clé.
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
	l.parts[p] = append(l.parts[p], Record{key, value, off}) // ② ajout seul
	return p, off
}

// Poll lit jusqu'à max enregistrements de la partition p pour un groupe,
// sans rien effacer : un autre groupe lira les mêmes.
func (l *Log) Poll(group string, p, max int) []Record {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.group[group] == nil {
		l.group[group] = make([]int, len(l.parts))
	}
	from := l.group[group][p]
	to := min(from+max, len(l.parts[p]))
	out := append([]Record(nil), l.parts[p][from:to]...)
	l.group[group][p] = to // ③ position validée par groupe
	return out
}

// Seek repositionne un groupe : rejouer, c'est reculer la position.
func (l *Log) Seek(group string, p, offset int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.group[group] == nil {
		l.group[group] = make([]int, len(l.parts))
	}
	l.group[group][p] = offset // ④
}
