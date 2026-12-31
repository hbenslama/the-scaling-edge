// Package cursor implémente le pattern P058 Pagination par curseur du
// livre The Scaling Edge : la page suivante commence après la dernière
// ligne vue, désignée par un curseur opaque, pas après N lignes sautées.
// Code compagnon testé : go test -race ./...
package cursor

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"
)

// Event : trié par date puis par identifiant, une clé unique.
type Event struct {
	Date string // 2026-07-14
	ID   string
}

func less(a, b Event) bool {
	return a.Date < b.Date || (a.Date == b.Date && a.ID < b.ID)
}

func encode(e Event) string {
	return base64.RawURLEncoding.EncodeToString([]byte(e.Date + "|" + e.ID))
}

func decode(c string) (Event, error) {
	b, err := base64.RawURLEncoding.DecodeString(c)
	d, id, ok := strings.Cut(string(b), "|")
	if err != nil || !ok {
		return Event{}, fmt.Errorf("curseur invalide")
	}
	return Event{d, id}, nil
}

// After renvoie au plus n concerts après le curseur, et le suivant.
// En SQL : WHERE (date, id) > ($1, $2) ORDER BY date, id LIMIT n + 1
func After(all []Event, cur string, n int) ([]Event, string, error) {
	i := 0
	if cur != "" {
		last, err := decode(cur)
		if err != nil {
			return nil, "", err
		}
		i = sort.Search(len(all), func(k int) bool { // ① chercher, pas sauter
			return less(last, all[k])
		})
	}
	end := min(i+n, len(all))
	page := all[i:end]
	next := ""
	if end < len(all) { // ② la ligne n + 1 dit s'il reste une page
		next = encode(page[len(page)-1]) // ③ opaque pour le client
	}
	return page, next, nil
}

// Offset : la version à éviter, pour comparer.
func Offset(all []Event, off, n int) []Event {
	return all[min(off, len(all)):min(off+n, len(all))]
}
