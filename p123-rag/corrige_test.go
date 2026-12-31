package rag

import (
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P123. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Tenanted cherche dans les seuls extraits du client : le filtre passe avant la similarité.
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
		return nil // client inconnu : aucun extrait, jamais « tous »
	}
	return ix.Search(q, k, minSim)
}

func TestNoPassageFromAnotherCustomer(t *testing.T) {
	embed := func(s string) []float64 { // un axe par mot suivi
		v := make([]float64, 3)
		for i, w := range []string{"refund", "door", "price"} {
			v[i] = float64(strings.Count(strings.ToLower(s), w))
		}
		return v
	}
	x := &Tenanted{Embed: embed, by: map[string]*Index{}}
	x.Add("lyon", Chunk{Source: "lyon", Text: "refund within 30 days"})
	for range 10 { // dix extraits plus proches, mais d'un autre client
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
