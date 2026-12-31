// Package priority implémente le pattern P025 File prioritaire du livre
// The Scaling Edge : deux files, l'urgente servie d'abord, et une part
// garantie à la file normale pour qu'elle ne soit jamais affamée.
// Code compagnon testé : go test -race ./...
package priority

import "sync"

// Queues : High passe devant, mais Low reçoit 1 tour sur Every.
type Queues struct {
	Every int // par exemple 5 : 1 message normal tous les 5
	mu    sync.Mutex
	high  []string
	low   []string
	turn  int
}

func (q *Queues) Push(msg string, urgent bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if urgent {
		q.high = append(q.high, msg)
	} else {
		q.low = append(q.low, msg)
	}
}

// Pop renvoie le prochain message à traiter, ou false si tout est vide.
func (q *Queues) Pop() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.turn++
	lowTurn := q.Every > 0 && q.turn%q.Every == 0 // ① tour garanti
	if len(q.high) > 0 && !(lowTurn && len(q.low) > 0) {
		m := q.high[0] // ② l'urgent d'abord
		q.high = q.high[1:]
		return m, true
	}
	if len(q.low) > 0 {
		m := q.low[0] // ③ sinon, ou à son tour, le normal
		q.low = q.low[1:]
		return m, true
	}
	return "", false
}
