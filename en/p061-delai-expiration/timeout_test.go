package timeout

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExpiredBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	time.Sleep(5 * time.Millisecond)
	called := false
	fn := func(context.Context) (string, error) {
		called = true
		return "", nil
	}
	_, err := Call(ctx, "x", time.Second, fn)
	if !errors.Is(err, ErrTimeout) || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}
