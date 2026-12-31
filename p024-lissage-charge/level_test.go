package level

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestDrainSmoothsBurst(t *testing.T) {
	in := make(chan string, 100)
	for i := range 20 {
		in <- fmt.Sprint(i) // le pic : 20 d'un coup
	}
	close(in)
	var mu sync.Mutex
	var stamps []time.Time
	start := time.Now()
	Drain(context.Background(), in, 5*time.Millisecond, func(string) {
		mu.Lock()
		stamps = append(stamps, time.Now())
		mu.Unlock()
	})
	if len(stamps) != 20 {
		t.Fatal(len(stamps))
	}
	if el := time.Since(start); el < 90*time.Millisecond {
		t.Fatalf("pic transmis tel quel : %v", el)
	}
	for i := 1; i < len(stamps); i++ {
		if stamps[i].Sub(stamps[i-1]) < 3*time.Millisecond {
			t.Fatalf("deux traitements trop rapprochés à %d", i)
		}
	}
}

func TestDrainStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { Drain(ctx, make(chan string), time.Millisecond, func(string) {}); close(done) }()
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Drain ne s'arrête pas")
	}
}

func TestRoom(t *testing.T) {
	var r Room
	a, b, c := r.Join(), r.Join(), r.Join()
	if r.Ahead(a) != 1 || r.Ahead(c) != 3 {
		t.Fatal(r.Ahead(a), r.Ahead(c))
	}
	r.Advance(2)
	if r.Ahead(a) != 0 || r.Ahead(b) != 0 || r.Ahead(c) != 1 {
		t.Fatal()
	}
	r.Advance(100)
	if r.serving != 3 {
		t.Fatal(r.serving)
	}
}
