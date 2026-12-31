package bulkhead

import (
	"context"
	"testing"
	"time"
)

func TestSlotReleasedOnPanic(t *testing.T) {
	b := New("x", 1, 10*time.Millisecond)
	func() {
		defer func() { recover() }()
		b.Do(context.Background(), func() error { panic("boum") })
	}()
	if b.InFlight() != 0 {
		t.Fatal("place non rendue")
	}
}
