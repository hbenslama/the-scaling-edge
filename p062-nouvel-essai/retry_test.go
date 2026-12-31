package retry

import (
	"context"
	"testing"
	"time"
)

func TestBackoffCapped(t *testing.T) {
	p := Default(nil)
	p.Rand = func() float64 { return 0.999 }
	if d := p.Backoff(10); d >= p.Cap {
		t.Fatalf("attente %v au-delà du plafond", d)
	}
}

func TestCancelStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := Default(nil)
	p.Base = time.Hour
	calls := 0
	_, err := p.Do(ctx, func() error { calls++; return Transient })
	if err == nil || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}
