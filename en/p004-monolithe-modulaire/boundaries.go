// Package boundaries implements the P004 Modular Monolith pattern from the
// book The Scaling Edge: an architecture test that enforces the direction
// of dependencies between modules.
// Tested companion code: go test -race ./...
package boundaries

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Violation: a module imports a module it is not allowed to use.
type Violation struct {
	From, To, File string
}

// Rules: for each module, the list of modules it may import.
type Rules map[string][]string

// Check walks root/modules/<module>/... and compares every internal import
// with the rules. modPath is the path of the Go module (go.mod).
func Check(root, modPath string, rules Rules) ([]Violation, error) {
	var out []Violation
	prefix := modPath + "/modules/"
	base := filepath.Join(root, "modules")
	walk := func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		rel, _ := filepath.Rel(base, path)
		rel = filepath.ToSlash(rel)
		from, _, _ := strings.Cut(rel, "/") // ① the file's module
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			sub, ok := strings.CutPrefix(p, prefix)
			if !ok {
				continue // standard or external library
			}
			to, _, _ := strings.Cut(sub, "/")
			if to != from && !slices.Contains(rules[from], to) {
				out = append(out, Violation{from, to, rel}) // ②
			}
		}
		return nil
	}
	err := filepath.WalkDir(base, walk)
	return out, err
}
