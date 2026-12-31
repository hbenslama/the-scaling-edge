package through

import (
	"errors"
	"testing"
)

func TestFailedWriteKeepsCache(t *testing.T) {
	c := New(func(string) (string, error) { return "a", nil },
		func(string, string) error { return errors.New("refused") })
	c.Get("k")
	if err := c.Put("k", "b"); err == nil {
		t.Fatal("error expected")
	}
	if v, _ := c.Get("k"); v != "a" {
		t.Fatalf("got %q", v)
	}
}
