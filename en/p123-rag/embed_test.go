package rag_test

import (
	"hash/fnv"
	"strings"
	"unicode"
)

// toyEmbed replaces a real embedding model in the tests: a bag of
// 6-letter stems, stop words removed, hashed over 256 dimensions.
func toyEmbed(s string) []float64 {
	stop := map[string]bool{"the": true, "a": true, "an": true,
		"of": true, "to": true, "in": true, "on": true, "for": true,
		"and": true, "if": true, "is": true, "my": true, "me": true,
		"i": true, "can": true, "or": true, "be": true, "at": true}
	v := make([]float64, 256)
	f := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	for _, w := range f {
		if stop[w] || len([]rune(w)) < 3 {
			continue
		}
		r := []rune(w)
		if len(r) > 6 {
			r = r[:6]
		}
		h := fnv.New32a()
		h.Write([]byte(string(r)))
		v[h.Sum32()%256]++
	}
	return v
}
