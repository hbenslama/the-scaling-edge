package rag

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// BuildPrompt assemble consigne, extraits numérotés et question, dans
// la limite d'un budget de mots.
func BuildPrompt(question string, chunks []Chunk, budget int) string {
	var b strings.Builder
	b.WriteString("Réponds uniquement à partir des extraits. Cite-les " +
		"par leur numéro, par exemple [1]. Si la réponse n'y est pas, " +
		"dis que tu ne sais pas.\n\n") // ④ la consigne d'ancrage
	used := 0
	for i, c := range chunks {
		n := len(strings.Fields(c.Text))
		if used+n > budget { // ⑤ on coupe les moins pertinents
			break
		}
		used += n
		fmt.Fprintf(&b, "[%d] (%s) %s\n", i+1, c.Source, c.Text)
	}
	fmt.Fprintf(&b, "\nQuestion : %s\n", question)
	return b.String()
}

var cite = regexp.MustCompile(`\[(\d+)\]`)

// Grounded vérifie que la réponse cite au moins un extrait fourni, et
// aucun extrait inexistant.
func Grounded(answer string, nChunks int) bool {
	refs := cite.FindAllStringSubmatch(answer, -1)
	if len(refs) == 0 {
		return strings.Contains(answer, "ne sais pas") // ⑥
	}
	for _, r := range refs {
		n, _ := strconv.Atoi(r[1])
		if n < 1 || n > nChunks {
			return false
		}
	}
	return true
}
