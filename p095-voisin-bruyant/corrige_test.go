package noisy

import (
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P095. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Weighted donne Weight tours de suite aux clients Pro, un aux autres.
type Weighted struct {
	FairQueue
	Weight map[string]int
	left   int
}

func (q *Weighted) Next() (tenant, job string, ok bool) {
	if len(q.order) == 0 {
		return "", "", false
	}
	n := len(q.order)
	tenant, job, ok = q.FairQueue.Next()
	if q.left == 0 {
		q.left = max(1, q.Weight[tenant])
	}
	if q.left--; len(q.order) < n {
		q.left = 0 // file vidée : le tour restant est perdu
	} else if q.left > 0 {
		q.next-- // rester sur le même client
	}
	return tenant, job, ok
}

func TestProGetsTwoTurns(t *testing.T) {
	q := &Weighted{Weight: map[string]int{"pro": 2}}
	for i := range 4 {
		for _, c := range []string{"a", "pro", "b"} {
			if c == "pro" || i < 2 {
				q.Push(c, "job")
			}
		}
	}
	var got []string
	for c, _, ok := q.Next(); ok; c, _, ok = q.Next() {
		got = append(got, c)
	}
	if s := strings.Join(got, " "); s != "a pro pro b a pro pro b" {
		t.Fatal(s)
	}
}
