// Package evaluation implements the P129 Continuous Evaluation and LLM
// Observability pattern from the book The Scaling Edge: a set of annotated
// cases scores each version of a prompt or model, and a regression blocks
// the delivery like a failing test.
// Tested companion code: go test -race ./...
package evaluation

import (
	"fmt"
	"strings"
)

// Case: a question, what the answer must contain and must never
// contain.
type Case struct {
	Question string
	MustHave []string
	MustNot  []string
	Critical bool // refund, safety, legal
}

// Score grades an answer from 0 to 1.
func Score(c Case, answer string) float64 {
	low := strings.ToLower(answer)
	for _, bad := range c.MustNot {
		if strings.Contains(low, strings.ToLower(bad)) {
			return 0 // ① one forbidden statement cancels everything
		}
	}
	if len(c.MustHave) == 0 {
		return 1
	}
	ok := 0
	for _, want := range c.MustHave {
		if strings.Contains(low, strings.ToLower(want)) {
			ok++
		}
	}
	return float64(ok) / float64(len(c.MustHave))
}

// Run scores a version on the whole set.
func Run(cases []Case, answer func(string) string) (float64, []string) {
	total := 0.0
	var critical []string
	for _, c := range cases {
		s := Score(c, answer(c.Question))
		total += s
		if c.Critical && s < 1 { // ② a critical case must be perfect
			critical = append(critical, c.Question)
		}
	}
	return total / float64(len(cases)), critical
}

// Gate decides whether the new version can ship.
func Gate(base, cand float64, critical []string, maxDrop float64) error {
	if len(critical) > 0 {
		return fmt.Errorf("blocked: critical case failing: %q",
			critical[0])
	}
	if base-cand > maxDrop { // ③ regression beyond tolerance
		return fmt.Errorf("blocked: score %.0f%% vs %.0f%%",
			100*cand, 100*base)
	}
	return nil
}
