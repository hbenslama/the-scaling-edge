package queue

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Solution to the exercise of entry P021. Statement and explanation:
// solutions/, at the root of the repository.

// Extend pushes back the deadline of a message still held; attempt is the delivery
// number received, which rules out a consumer whose message was redelivered.
func (q *Queue) Extend(id string, attempt int, d time.Duration) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	for _, e := range q.items {
		if e.msg.ID == id && e.msg.Attempts == attempt && now.Before(e.invisible) {
			e.invisible = now.Add(d)
			return true
		}
	}
	return false
}

func TestExtendKeepsALongJobHidden(t *testing.T) {
	now := time.Unix(0, 0)
	q := New(30 * time.Second)
	q.now = func() time.Time { return now }
	q.Send("m1", nil)
	m, _ := q.Receive(context.Background())
	for range 3 { // 75 s of work, extended every 25 s
		now = now.Add(25 * time.Second)
		if !q.Extend(m.ID, m.Attempts, 30*time.Second) {
			t.Fatal("extension refused")
		}
		if _, err := q.Receive(context.Background()); !errors.Is(err, ErrEmpty) {
			t.Fatal("the message is visible while processed")
		}
	}
	now = now.Add(31 * time.Second)
	if q.Extend(m.ID, m.Attempts, time.Minute) {
		t.Fatal("deadline passed: too late to extend")
	}
	if again, err := q.Receive(context.Background()); err != nil || again.Attempts != 2 {
		t.Fatalf("%+v %v", again, err)
	}
}
