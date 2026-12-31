package idempotency

import (
	"errors"
	"testing"
)

func TestFailureFreesKey(t *testing.T) {
	s := NewStore()
	fail := func() (string, error) { return "", errors.New("x") }
	s.Do("k", []byte("a"), fail)
	ok := func() (string, error) { return "ok", nil }
	if r, err := s.Do("k", []byte("a"), ok); err != nil || r != "ok" {
		t.Fatalf("r=%q err=%v", r, err)
	}
}
