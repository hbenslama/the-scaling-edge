package batch

import (
	"fmt"
	"maps"
	"slices"
	"testing"
)

// Corrigé de l'exercice de la fiche P059. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Chunked découpe un lot en requêtes d'au plus size clés.
func Chunked(size int, fn BatchFn) BatchFn {
	return func(keys []string) map[string]string {
		out := make(map[string]string, len(keys))
		for part := range slices.Chunk(keys, size) {
			maps.Copy(out, fn(part))
		}
		return out
	}
}

func TestChunksOfOneHundred(t *testing.T) {
	var sizes []int
	l := New(Chunked(100, func(keys []string) map[string]string {
		sizes = append(sizes, len(keys))
		m := map[string]string{}
		for _, k := range keys {
			m[k] = "v" + k
		}
		return m
	}))
	var vals []*Value
	for i := range 250 {
		vals = append(vals, l.Load(fmt.Sprint(i)))
	}
	l.Dispatch()
	if !slices.Equal(sizes, []int{100, 100, 50}) || vals[249].V != "v249" {
		t.Fatalf("%v %q", sizes, vals[249].V)
	}
}
