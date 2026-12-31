package aggregate

import (
	"context"
	"errors"
	"testing"
	"time"
)

func val(v any, d time.Duration) func(context.Context) (any, error) {
	return func(ctx context.Context) (any, error) {
		select {
		case <-time.After(d):
			return v, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func TestParallelAndPartial(t *testing.T) {
	start := time.Now()
	r, err := Aggregate(context.Background(), 100*time.Millisecond, map[string]Part{
		"event": {val("jazz", 30*time.Millisecond), true},
		"seats": {val(12, 30*time.Millisecond), true},
		"reco":  {val("x", time.Second), false},
	})
	if err != nil {
		t.Fatal(err)
	}
	if el := time.Since(start); el > 300*time.Millisecond {
		t.Fatalf("pas parallèle : %v", el)
	}
	if r.Data["event"] != "jazz" || len(r.Missing) != 1 || r.Missing[0] != "reco" {
		t.Fatalf("%+v", r)
	}
}

func TestRequiredFailure(t *testing.T) {
	_, err := Aggregate(context.Background(), time.Second, map[string]Part{
		"event": {func(context.Context) (any, error) { return nil, errors.New("down") }, true},
	})
	if err == nil {
		t.Fatal("erreur attendue")
	}
}
