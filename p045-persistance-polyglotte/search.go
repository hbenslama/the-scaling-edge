// Package polyglot implémente le pattern P045 Persistance polyglotte du
// livre The Scaling Edge : la base relationnelle reste la source de
// vérité ; un index inversé, alimenté par événements, sert la recherche
// plein texte. Code compagnon testé : go test -race ./...
package polyglot

import (
	"slices"
	"strings"
	"sync"
)

var folds = strings.NewReplacer("é", "e", "è", "e", "ê", "e", "à", "a",
	"â", "a", "î", "i", "ô", "o", "û", "u", "ù", "u", "ç", "c")

// tokens découpe et normalise : « Opéra » et « opera » se retrouvent.
func tokens(s string) []string {
	s = folds.Replace(strings.ToLower(s))
	return strings.FieldsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
}

// Index : mot -> identifiants des concerts qui le contiennent.
type Index struct {
	mu    sync.RWMutex
	words map[string][]string
	docs  map[string][]string // concert -> ses mots, pour réindexer
}

func NewIndex() *Index {
	return &Index{words: map[string][]string{}, docs: map[string][]string{}}
}

// Put (ré)indexe un concert ; appelé par l'abonné aux événements.
func (x *Index) Put(id, text string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, w := range x.docs[id] { // ① retirer l'ancienne version
		x.words[w] = slices.DeleteFunc(x.words[w],
			func(d string) bool { return d == id })
	}
	ws := tokens(text)
	x.docs[id] = ws
	for _, w := range ws {
		if !slices.Contains(x.words[w], id) {
			x.words[w] = append(x.words[w], id) // ② mot -> concert
		}
	}
}

// Search renvoie les concerts qui contiennent tous les mots demandés.
func (x *Index) Search(q string) []string {
	x.mu.RLock()
	defer x.mu.RUnlock()
	var out []string
	for i, w := range tokens(q) {
		ids := x.words[w]
		if i == 0 {
			out = slices.Clone(ids)
			continue
		}
		out = slices.DeleteFunc(out, func(d string) bool { // ③ intersection
			return !slices.Contains(ids, d)
		})
	}
	slices.Sort(out)
	return out
}
