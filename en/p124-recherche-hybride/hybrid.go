// Package hybrid implements the P124 Hybrid Vector and Keyword Search
// pattern from the book The Scaling Edge: documents are ranked by BM25 and
// by vector similarity, then the two rankings are merged by rank.
// Tested companion code: go test -race ./...
package hybrid

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// Doc: a document and its ID.
type Doc struct{ ID, Text string }

func tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-'
	}) // ① the hyphen stays: SC-48213 is a single term
}

// BM25 ranks the documents by lexical relevance.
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
		idf := math.Log(1 + (float64(len(docs))-n+0.5)/(n+0.5)) // rare term: high weight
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

// RRF merges rankings: each rank r earns 1 / (k + r).
func RRF(k float64, rankings ...[]string) []string {
	score := map[string]float64{}
	for _, r := range rankings {
		for i, id := range r {
			score[id] += 1 / (k + float64(i+1)) // ② only the rank counts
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
