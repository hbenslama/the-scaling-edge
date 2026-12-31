// Package hybride implémente le pattern P124 Recherche hybride
// vectorielle et lexicale du livre The Scaling Edge : on classe les
// documents par BM25 et par similarité vectorielle, puis on fusionne les
// deux classements par leurs rangs.
// Code compagnon testé : go test -race ./...
package hybride

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// Doc : un document et son identifiant.
type Doc struct{ ID, Text string }

func tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-'
	}) // ① le tiret reste : SC-48213 est un seul terme
}

// BM25 classe les documents par pertinence lexicale.
func BM25(docs []Doc, query string) []string {
	const k1, b = 1.2, 0.75
	tf := make([]map[string]int, len(docs))
	df := map[string]int{}
	total := 0
	for i, d := range docs {
		tf[i] = map[string]int{}
		ts := tokens(d.Text)
		total += len(ts)
		for _, t := range ts {
			if tf[i][t] == 0 {
				df[t]++
			}
			tf[i][t]++
		}
	}
	avg := float64(total) / float64(len(docs))
	score := map[string]float64{}
	for _, q := range tokens(query) {
		n := float64(df[q])
		idf := math.Log(1 + (float64(len(docs))-n+0.5)/(n+0.5)) // terme rare : poids fort
		for i, d := range docs {
			f := float64(tf[i][q])
			dl := float64(len(tokens(d.Text)))
			score[d.ID] += idf * f * (k1 + 1) / (f + k1*(1-b+b*dl/avg))
		}
	}
	var ids []string
	for id, s := range score {
		if s > 0 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool {
		if score[ids[i]] != score[ids[j]] {
			return score[ids[i]] > score[ids[j]]
		}
		return ids[i] < ids[j]
	})
	return ids
}

// RRF fusionne des classements : chaque rang r rapporte 1 / (k + r).
func RRF(k float64, rankings ...[]string) []string {
	score := map[string]float64{}
	for _, r := range rankings {
		for i, id := range r {
			score[id] += 1 / (k + float64(i+1)) // ② seul le rang compte
		}
	}
	ids := make([]string, 0, len(score))
	for id := range score {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if score[ids[i]] != score[ids[j]] {
			return score[ids[i]] > score[ids[j]]
		}
		return ids[i] < ids[j]
	})
	return ids
}
