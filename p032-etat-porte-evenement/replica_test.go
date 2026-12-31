package replica

import (
	"errors"
	"testing"
)

func TestOrderAndDuplicates(t *testing.T) {
	r := New()
	r.Apply(EventChanged{EventID: "e42", Capacity: 800, Version: 2})
	if r.Apply(EventChanged{EventID: "e42", Capacity: 500, Version: 1}) {
		t.Fatal("version ancienne appliquée")
	}
	if r.Apply(EventChanged{EventID: "e42", Capacity: 800, Version: 2}) {
		t.Fatal("doublon appliqué")
	}
	e, _ := r.Get("e42")
	if e.Capacity != 800 {
		t.Fatal(e)
	}
	r.Apply(EventChanged{EventID: "e42", Version: 3, Deleted: true})
	if _, err := r.Get("e42"); !errors.Is(err, ErrUnknown) {
		t.Fatal(err)
	}
}
