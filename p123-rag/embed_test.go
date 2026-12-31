package rag_test

import (
	"hash/fnv"
	"strings"
	"unicode"
)

// toyEmbed remplace un vrai modèle d'embedding pour les tests : sac de
// racines de 6 lettres, mots vides retirés, hachées sur 256 dimensions.
func toyEmbed(s string) []float64 {
	stop := map[string]bool{"le": true, "la": true, "les": true,
		"de": true, "des": true, "du": true, "un": true, "une": true,
		"et": true, "si": true, "est": true, "mon": true, "me": true,
		"je": true, "puis": true, "en": true, "à": true, "au": true}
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
