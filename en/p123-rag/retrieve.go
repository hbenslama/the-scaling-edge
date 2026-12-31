// Package rag implements the P123 Retrieval-Augmented Generation pattern
// from the book The Scaling Edge: company documents are split, the
// passages close to the question are retrieved, and the model is asked to
// answer from them alone, citing them.
// Tested companion code: go test -race ./...
package rag

import (
	"math"
	"sort"
	"strings"
)

// Chunk: a passage, with its source for the citation.
type Chunk struct {
	Source, Text string
	vec          []float64
}

// Split cuts a text into passages of size words, overlapping by
// overlap words so as not to cut a rule in two.
func Split(source, text string, size, overlap int) []Chunk {
	words := strings.Fields(text)
	var out []Chunk
	for start := 0; start < len(words); start += size - overlap { // ①
		end := min(start+size, len(words))
		out = append(out, Chunk{Source: source,
			Text: strings.Join(words[start:end], " ")})
		if end == len(words) {
			break
		}
	}
	return out
}

// Index: the passages and their vectors.
type Index struct {
	Embed  func(string) []float64 // the embedding model
	chunks []Chunk
}

// Add computes the vector of each passage once, at indexing time.
func (ix *Index) Add(cs ...Chunk) {
	for _, c := range cs {
		c.vec = ix.Embed(c.Text) // ② cost paid on write
		ix.chunks = append(ix.chunks, c)
	}
}

// Search returns the k closest passages above minSim.
func (ix *Index) Search(q string, k int, minSim float64) []Chunk {
	qv := ix.Embed(q)
	type hit struct {
		c   Chunk
		sim float64
	}
	var hits []hit
	for _, c := range ix.chunks {
		if s := cosine(qv, c.vec); s >= minSim { // ③ threshold
			hits = append(hits, hit{c, s})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		return hits[i].sim > hits[j].sim
	})
	var out []Chunk
	for i := 0; i < len(hits) && i < k; i++ {
		out = append(out, hits[i].c)
	}
	return out
}

func cosine(a, b []float64) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
