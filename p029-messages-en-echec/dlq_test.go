package dlq

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestDecide(t *testing.T) {
	transient := errors.New("timeout")
	bad := Permanent{errors.New("JSON invalide")}
	cases := []struct {
		err      error
		attempts int
		want     Outcome
	}{
		{nil, 1, Done},
		{transient, 1, Retry},
		{transient, 5, DeadLetter},
		{bad, 1, DeadLetter},
		{fmt.Errorf("traitement : %w", bad), 1, DeadLetter},
	}
	for _, c := range cases {
		if got := Decide(c.err, c.attempts, 5); got != c.want {
			t.Errorf("%v / %d : %v", c.err, c.attempts, got)
		}
	}
}

func TestBackoff(t *testing.T) {
	b, m := time.Second, time.Minute
	got := []time.Duration{Backoff(1, b, m), Backoff(2, b, m), Backoff(4, b, m), Backoff(10, b, m), Backoff(70, b, m)}
	want := []time.Duration{time.Second, 2 * time.Second, 8 * time.Second, time.Minute, time.Minute}
	for i := range got {
		if got[i] != want[i] {
			t.Fatal(got)
		}
	}
}
