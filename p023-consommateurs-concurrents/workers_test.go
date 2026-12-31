package workers

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNeeded(t *testing.T) {
	// 1 400 messages/s, 50 ms chacun, 70 % d'occupation : 100 consommateurs.
	if n := Needed(1400, 50*time.Millisecond, 0.7); n != 100 {
		t.Fatal(n)
	}
	if n := Needed(10, 10*time.Millisecond, 0.7); n != 1 {
		t.Fatal(n)
	}
}

func TestRunSharesWork(t *testing.T) {
	var mu sync.Mutex
	queue := []string{}
	for i := range 200 {
		queue = append(queue, fmt.Sprint(i))
	}
	next := func() (string, bool) {
		mu.Lock()
		defer mu.Unlock()
		if len(queue) == 0 {
			return "", false
		}
		id := queue[0]
		queue = queue[1:]
		return id, true
	}
	var acked, maxActive, active atomic.Int64
	handle := func(_ context.Context, id string) error {
		a := active.Add(1)
		for {
			m := maxActive.Load()
			if a <= m || maxActive.CompareAndSwap(m, a) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		active.Add(-1)
		if id == "13" {
			return errors.New("échec")
		}
		return nil
	}
	start := time.Now()
	Run(context.Background(), 8, next, handle, func(string) { acked.Add(1) })
	if acked.Load() != 199 {
		t.Fatal(acked.Load())
	}
	if maxActive.Load() < 2 || time.Since(start) > 150*time.Millisecond {
		t.Fatalf("pas de parallélisme : max %d, %v", maxActive.Load(), time.Since(start))
	}
}
