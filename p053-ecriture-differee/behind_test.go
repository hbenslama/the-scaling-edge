package behind

import (
	"errors"
	"testing"
)

func TestFailedFlushKeepsCounts(t *testing.T) {
	fail := true
	got := map[string]int{}
	c := New(100, func(b map[string]int) error {
		if fail {
			return errors.New("panne")
		}
		for k, n := range b {
			got[k] += n
		}
		return nil
	})
	c.Add("e", 5)
	if c.Flush() == nil {
		t.Fatal("erreur attendue")
	}
	c.Add("e", 2)
	fail = false
	c.Flush()
	if got["e"] != 7 {
		t.Fatalf("obtenu %d", got["e"])
	}
}
