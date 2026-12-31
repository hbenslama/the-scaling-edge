package oidc

import (
	"testing"
	"time"
)

func TestAlgNoneRejected(t *testing.T) {
	// {"alg":"none","kid":"k1"} . {"iss":"x"} . signature vide
	tok := "eyJhbGciOiJub25lIiwia2lkIjoiazEifQ.eyJpc3MiOiJ4In0."
	if _, err := (Verifier{}).Verify(tok, time.Now()); err != ErrFormat {
		t.Fatalf("obtenu %v", err)
	}
}

func TestPKCE(t *testing.T) {
	v := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	if !CheckPKCE(Challenge(v), v) || CheckPKCE(Challenge(v), "autre") {
		t.Fatal("PKCE incorrect")
	}
}
