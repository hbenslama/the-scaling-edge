// Package rag implémente le pattern P123 Génération augmentée par
// récupération du livre The Scaling Edge : on découpe les documents de
// l'entreprise, on retrouve les extraits proches de la question, et on
// demande au modèle de répondre à partir d'eux seuls, en les citant.
// Code compagnon testé : go test -race ./...
package rag

import (
	"math"
	"sort"
	"strings"
)

// Chunk : un extrait, avec sa source pour la citation.
type Chunk struct {
	Source, Text string
	vec          []float64
}

// Split découpe un texte en extraits de size mots, qui se chevauchent
// de overlap mots pour ne pas couper une règle en deux.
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

// Index : les extraits et leurs vecteurs.
type Index struct {
	Embed  func(string) []float64 // le modèle d'embedding
	chunks []Chunk
}

// Add calcule le vecteur de chaque extrait une fois, à l'indexation.
func (ix *Index) Add(cs ...Chunk) {
	for _, c := range cs {
		c.vec = ix.Embed(c.Text) // ② coût payé à l'écriture
		ix.chunks = append(ix.chunks, c)
	}
}

// Search renvoie les k extraits les plus proches au-dessus de minSim.
func (ix *Index) Search(q string, k int, minSim float64) []Chunk {
	qv := ix.Embed(q)
	type hit struct {
		c   Chunk
		sim float64
	}
	var hits []hit
	for _, c := range ix.chunks {
		if s := cosine(qv, c.vec); s >= minSim { // ③ seuil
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
