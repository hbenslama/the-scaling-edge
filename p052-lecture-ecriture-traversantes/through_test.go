package through

import (
	"errors"
	"testing"
)

func TestFailedWriteKeepsCache(t *testing.T) {
	c := New(func(string) (string, error) { return "a", nil },
		func(string, string) error { return errors.New("refus") })
	c.Get("k")
	if err := c.Put("k", "b"); err == nil {
		t.Fatal("erreur attendue")
	}
	if v, _ := c.Get("k"); v != "a" {
		t.Fatalf("obtenu %q", v)
	}
}
