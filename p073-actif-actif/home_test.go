package activeactive

import "testing"

func TestWriteRefusedWhenHomeDown(t *testing.T) {
	r := New("a", "b")
	r.Attach("u", "a")
	r.healthy["a"] = false
	if _, err := r.Route("u", "b", true); err != ErrNoRegion {
		t.Fatalf("obtenu %v", err)
	}
}
