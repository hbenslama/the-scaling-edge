package polyglot

import (
	"reflect"
	"testing"
)

func TestSearch(t *testing.T) {
	x := NewIndex()
	x.Put("e1", "Nuit du jazz à l'Opéra de Lyon")
	x.Put("e2", "Jazz manouche, Lille")
	x.Put("e3", "Opéra : Carmen")
	if got := x.Search("jazz"); !reflect.DeepEqual(got, []string{"e1", "e2"}) {
		t.Fatal(got)
	}
	if got := x.Search("opera jazz"); !reflect.DeepEqual(got, []string{"e1"}) {
		t.Fatal(got)
	}
	x.Put("e1", "Nuit du blues")
	if got := x.Search("jazz"); !reflect.DeepEqual(got, []string{"e2"}) {
		t.Fatal("ancienne version encore indexée", got)
	}
}
