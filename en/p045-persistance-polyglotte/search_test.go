package polyglot

import (
	"reflect"
	"testing"
)

func TestSearch(t *testing.T) {
	x := NewIndex()
	x.Put("e1", "Jazz Night at the Opéra de Lyon")
	x.Put("e2", "Gypsy jazz, Lille")
	x.Put("e3", "Opéra: Carmen")
	if got := x.Search("jazz"); !reflect.DeepEqual(got, []string{"e1", "e2"}) {
		t.Fatal(got)
	}
	if got := x.Search("opera jazz"); !reflect.DeepEqual(got, []string{"e1"}) {
		t.Fatal(got)
	}
	x.Put("e1", "Blues Night")
	if got := x.Search("jazz"); !reflect.DeepEqual(got, []string{"e2"}) {
		t.Fatal("old version still indexed", got)
	}
}
