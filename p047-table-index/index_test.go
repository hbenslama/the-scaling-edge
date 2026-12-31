package indextable

import "testing"

func TestIndex(t *testing.T) {
	x := New()
	x.Add("Alice@Mail.fr ", Location{12, "cmd-1"})
	x.Add("alice@mail.fr", Location{12, "cmd-1"})
	x.Add("alice@mail.fr", Location{305, "cmd-9"})
	l := x.Lookup("ALICE@mail.fr")
	if len(l) != 2 {
		t.Fatal(l)
	}
	if s := Shards(l); len(s) != 2 || s[0] != 12 || s[1] != 305 {
		t.Fatal(s)
	}
	if len(x.Lookup("bob@mail.fr")) != 0 {
		t.Fatal()
	}
}
