package health

import (
	"context"
	"testing"
	"time"
)

func TestSlowCheckTimesOut(t *testing.T) {
	slow := func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
	c := &Checker{Timeout: 20 * time.Millisecond,
		Checks: map[string]Check{"lent": slow}}
	start := time.Now()
	_, ok := c.Ready(context.Background())
	if ok || time.Since(start) > time.Second {
		t.Fatal("la vérification lente doit échouer vite")
	}
}
