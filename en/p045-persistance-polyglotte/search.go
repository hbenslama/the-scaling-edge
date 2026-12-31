// Package polyglot implements the P045 Polyglot Persistence pattern from
// the book The Scaling Edge: the relational database remains the source of
// truth; an inverted index, fed by events, serves full-text search.
// Tested companion code: go test -race ./...
package polyglot

import (
	"slices"
	"strings"
	"sync"
)

var folds = strings.NewReplacer("é", "e", "è", "e", "ê", "e", "à", "a",
	"â", "a", "î", "i", "ô", "o", "û", "u", "ù", "u", "ç", "c")

// tokens splits and normalizes: "Opéra" and "opera" match.
func tokens(s string) []string {
	s = folds.Replace(strings.ToLower(s))
	return strings.FieldsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
}

// Index: word -> IDs of the concerts that contain it.
type Index struct {
	mu    sync.RWMutex
	words map[string][]string
	docs  map[string][]string // concert -> its words, for reindexing
}

func NewIndex() *Index {
	return &Index{words: map[string][]string{}, docs: map[string][]string{}}
}

// Put (re)indexes a concert; called by the event subscriber.
func (x *Index) Put(id, text string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, w := range x.docs[id] { // ① remove the old version
		x.words[w] = slices.DeleteFunc(x.words[w],
			func(d string) bool { return d == id })
	}
	ws := tokens(text)
	x.docs[id] = ws
	for _, w := range ws {
		if !slices.Contains(x.words[w], id) {
			x.words[w] = append(x.words[w], id) // ② word -> concert
		}
	}
}

// Search returns the concerts that contain every requested word.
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
