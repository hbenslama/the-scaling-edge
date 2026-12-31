// Package cursor implements the P058 Cursor Pagination pattern from the
// book The Scaling Edge: the next page starts after the last row seen,
// designated by an opaque cursor, not after N skipped rows.
// Tested companion code: go test -race ./...
package cursor

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"
)

// Event: sorted by date then by ID, a unique key.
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
		return Event{}, fmt.Errorf("invalid cursor")
	}
	return Event{d, id}, nil
}

// After returns at most n concerts after the cursor, and the next one.
// In SQL: WHERE (date, id) > ($1, $2) ORDER BY date, id LIMIT n + 1
func After(all []Event, cur string, n int) ([]Event, string, error) {
	i := 0
	if cur != "" {
		last, err := decode(cur)
		if err != nil {
			return nil, "", err
		}
		i = sort.Search(len(all), func(k int) bool { // ① seek, do not skip
			return less(last, all[k])
		})
	}
	end := min(i+n, len(all))
	page := all[i:end]
	next := ""
	if end < len(all) { // ② row n + 1 tells whether a page remains
		next = encode(page[len(page)-1]) // ③ opaque to the client
	}
	return page, next, nil
}

// Offset: the version to avoid, for comparison.
func Offset(all []Event, off, n int) []Event {
	return all[min(off, len(all)):min(off+n, len(all))]
}
