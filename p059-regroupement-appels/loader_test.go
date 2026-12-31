package batch

import "testing"

func TestMissingKeyEmpty(t *testing.T) {
	l := New(func([]string) map[string]string { return nil })
	v := l.Load("x")
	l.Dispatch()
	if v.V != "" || l.Calls != 1 {
		t.Fatalf("obtenu %q, %d", v.V, l.Calls)
	}
	l.Dispatch()
	if l.Calls != 1 {
		t.Fatal("un lot vide ne doit rien envoyer")
	}
}
