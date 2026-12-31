package plog

import "testing"

func TestOrderPerKeyAndGroups(t *testing.T) {
	l := New(4)
	for _, v := range []string{"placed", "paid", "refunded"} {
		l.Append("ord-81", v)
	}
	l.Append("ord-82", "placed")
	p := l.Partition("ord-81")
	a := l.Poll("tickets", p, 10)
	var got []string
	for _, r := range a {
		if r.Key == "ord-81" {
			got = append(got, r.Value)
		}
	}
	if len(got) != 3 || got[0] != "placed" || got[2] != "refunded" {
		t.Fatal(got)
	}
	if len(l.Poll("tickets", p, 10)) != 0 {
		t.Fatal("reread without Seek")
	}
	if len(l.Poll("analytics", p, 10)) != len(a) {
		t.Fatal("groups are not independent")
	}
	l.Seek("tickets", p, 0)
	if len(l.Poll("tickets", p, 10)) != len(a) {
		t.Fatal("replay impossible")
	}
}
