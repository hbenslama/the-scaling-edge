package rag

import (
	"strings"
	"testing"
)

// Solution to the exercise of entry P123. Statement and explanation:
// solutions/, at the root of the repository.

// Tenanted searches the customer's passages only: the filter comes before similarity.
type Tenanted struct {
	Embed func(string) []float64
	by    map[string]*Index
}

func (x *Tenanted) Add(tenant string, cs ...Chunk) {
	if x.by[tenant] == nil {
		x.by[tenant] = &Index{Embed: x.Embed}
	}
	x.by[tenant].Add(cs...)
}

func (x *Tenanted) Search(tenant, q string, k int, minSim float64) []Chunk {
	ix := x.by[tenant]
	if tenant == "" || ix == nil {
		return nil // unknown customer: no passage, never "all"
	}
	return ix.Search(q, k, minSim)
}

func TestNoPassageFromAnotherCustomer(t *testing.T) {
	embed := func(s string) []float64 { // one axis per tracked word
		v := make([]float64, 3)
		for i, w := range []string{"refund", "door", "price"} {
			v[i] = float64(strings.Count(strings.ToLower(s), w))
		}
		return v
	}
	x := &Tenanted{Embed: embed, by: map[string]*Index{}}
	x.Add("lyon", Chunk{Source: "lyon", Text: "refund within 30 days"})
	for range 10 { // ten closer passages, but from another customer
		x.Add("paris", Chunk{Source: "paris", Text: "refund refund refund"})
	}
	got := x.Search("lyon", "refund ?", 5, 0.5)
	if len(got) != 1 || got[0].Source != "lyon" {
		t.Fatalf("%+v", got)
	}
	if got := x.Search("", "refund ?", 5, 0); got != nil {
		t.Fatalf("%+v", got)
	}
}
