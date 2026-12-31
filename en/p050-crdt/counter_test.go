package crdt

import "testing"

func TestMergeOrderIndependent(t *testing.T) {
	a, b, c := New("a"), New("b"), New("c")
	a.Inc()
	b.Inc()
	b.Inc()
	c.Dec()
	x, y := New("x"), New("y")
	x.Merge(a)
	x.Merge(b)
	x.Merge(c)
	y.Merge(c)
	y.Merge(b)
	y.Merge(a)
	y.Merge(a)
	if x.Value() != 2 || y.Value() != 2 {
		t.Fatalf("x=%d y=%d", x.Value(), y.Value())
	}
}
