package priority

import (
	"fmt"
	"testing"
)

func TestHighFirstButNoStarvation(t *testing.T) {
	q := &Queues{Every: 4}
	for i := range 20 {
		q.Push(fmt.Sprint("h", i), true)
	}
	for i := range 3 {
		q.Push(fmt.Sprint("l", i), false)
	}
	var order []string
	for {
		m, ok := q.Pop()
		if !ok {
			break
		}
		order = append(order, m)
	}
	if len(order) != 23 || order[0] != "h0" {
		t.Fatal(order)
	}
	if order[3] != "l0" || order[7] != "l1" || order[11] != "l2" {
		t.Fatal("normal queue starved:", order)
	}
}

func TestLowWhenHighEmpty(t *testing.T) {
	q := &Queues{Every: 10}
	q.Push("l", false)
	if m, _ := q.Pop(); m != "l" {
		t.Fatal(m)
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("queue empty")
	}
}
