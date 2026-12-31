// Package versioning implements the P020 API-First Contracts and
// Versioning pattern from the book The Scaling Edge: the code only
// produces the latest version; change modules bring it back, step by step,
// to the version the client pinned.
// Tested companion code: go test -race ./...
package versioning

import (
	"errors"
	"slices"
)

// Change: a dated compatibility break, and its reverse translation.
type Change struct {
	Version string // date of the version that introduces the break
	Note    string
	Down    func(body map[string]any) // new shape -> old
}

var ErrUnknownVersion = errors.New("versioning: unknown version")

// Render starts from the response in the latest shape and applies, from
// newest to oldest, every change later than pinned.
func Render(body map[string]any, pinned string, changes []Change,
	known []string) (map[string]any, error) {
	if !slices.Contains(known, pinned) { // ① closed, listed versions
		return nil, ErrUnknownVersion
	}
	out := clone(body)
	for i := len(changes) - 1; i >= 0; i-- { // ② in reverse
		if changes[i].Version > pinned { // YYYY-MM-DD dates: lexical order
			changes[i].Down(out)
		}
	}
	return out, nil
}

func clone(m map[string]any) map[string]any {
	c := make(map[string]any, len(m))
	for k, v := range m {
		if sub, ok := v.(map[string]any); ok {
			v = clone(sub)
		}
		c[k] = v
	}
	return c
}
