package rag

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// BuildPrompt assembles instruction, numbered passages and question,
// within a word budget.
func BuildPrompt(question string, chunks []Chunk, budget int) string {
	var b strings.Builder
	b.WriteString("Answer only from the passages. Cite them by number, " +
		"for example [1]. If the answer is not there, say you " +
		"don't know.\n\n") // ④ the grounding instruction
	used := 0
	for i, c := range chunks {
		n := len(strings.Fields(c.Text))
		if used+n > budget { // ⑤ drop the least relevant
			break
		}
		used += n
		fmt.Fprintf(&b, "[%d] (%s) %s\n", i+1, c.Source, c.Text)
	}
	fmt.Fprintf(&b, "\nQuestion: %s\n", question)
	return b.String()
}

var cite = regexp.MustCompile(`\[(\d+)\]`)

// Grounded checks that the answer cites at least one passage provided,
// and no passage that does not exist.
func Grounded(answer string, nChunks int) bool {
	refs := cite.FindAllStringSubmatch(answer, -1)
	if len(refs) == 0 {
		return strings.Contains(answer, "don't know") // ⑥
	}
	for _, r := range refs {
		n, _ := strconv.Atoi(r[1])
		if n < 1 || n > nChunks {
			return false
		}
	}
	return true
}
