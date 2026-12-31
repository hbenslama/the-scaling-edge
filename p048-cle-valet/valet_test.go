package valet

import (
	"strings"
	"testing"
	"time"
)

func TestOtherPathRejected(t *testing.T) {
	s := NewSigner([]byte("k"))
	now := time.Unix(1000, 0)
	u := s.Grant("PUT", "/affiches/a.jpg", time.Minute, now)
	u = strings.Replace(u, "a.jpg", "b.jpg", 1)
	if err := s.Check("PUT", u, now); err != ErrSignature {
		t.Fatalf("attendu signature invalide, obtenu %v", err)
	}
}

func TestOtherSecretRejected(t *testing.T) {
	now := time.Unix(1000, 0)
	u := NewSigner([]byte("a")).Grant("PUT", "/x", time.Minute, now)
	if err := NewSigner([]byte("b")).Check("PUT", u, now); err != ErrSignature {
		t.Fatalf("obtenu %v", err)
	}
}
