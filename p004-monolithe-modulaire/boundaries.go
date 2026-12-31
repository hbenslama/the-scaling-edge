// Package boundaries implémente le pattern P004 Monolithe modulaire du livre
// The Scaling Edge : un test d'architecture qui fait respecter le sens des
// dépendances entre modules. Code compagnon testé : go test -race ./...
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

// Violation : un module importe un module qu'il n'a pas le droit d'utiliser.
type Violation struct {
	From, To, File string
}

// Rules : pour chaque module, la liste des modules qu'il peut importer.
type Rules map[string][]string

// Check parcourt root/modules/<module>/... et compare chaque import interne
// aux règles. modPath est le chemin du module Go (go.mod).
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
		from, _, _ := strings.Cut(rel, "/") // ① module du fichier
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			sub, ok := strings.CutPrefix(p, prefix)
			if !ok {
				continue // bibliothèque standard ou externe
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
