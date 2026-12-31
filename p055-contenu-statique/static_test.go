package static

import "testing"

func TestStable(t *testing.T) {
	a := Fingerprint("plan.svg", []byte("x"))
	b := Fingerprint("plan.svg", []byte("x"))
	if a != b {
		t.Fatalf("%s != %s", a, b)
	}
}
