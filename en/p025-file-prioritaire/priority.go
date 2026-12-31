// Package priority implements the P025 Priority Queue pattern from the
// book The Scaling Edge: two queues, the urgent one served first, and a
// share guaranteed to the normal queue so that it never starves.
// Tested companion code: go test -race ./...
package priority

import "sync"

// Queues: High goes first, but Low gets 1 turn in Every.
type Queues struct {
	Every int // e.g. 5: 1 normal message out of every 5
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

// Pop returns the next message to process, or false if all is empty.
func (q *Queues) Pop() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.turn++
	lowTurn := q.Every > 0 && q.turn%q.Every == 0 // ① guaranteed turn
	if len(q.high) > 0 && !(lowTurn && len(q.low) > 0) {
		m := q.high[0] // ② urgent first
		q.high = q.high[1:]
		return m, true
	}
	if len(q.low) > 0 {
		m := q.low[0] // ③ otherwise, or on its turn, normal
		q.low = q.low[1:]
		return m, true
	}
	return "", false
}
