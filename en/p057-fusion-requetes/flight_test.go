package flight

import (
	"errors"
	"testing"
)

func TestErrorShared(t *testing.T) {
	var g Group
	_, err := g.Do("k", func() (string, error) { return "", errors.New("x") })
	if err == nil {
		t.Fatal("error expected")
	}
	v, _ := g.Do("k", func() (string, error) { return "ok", nil })
	if v != "ok" {
		t.Fatalf("got %q", v)
	}
}
