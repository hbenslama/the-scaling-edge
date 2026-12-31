package boundaries

import (
	"os"
	"path/filepath"
	"testing"
)

const mod = "github.com/scena/app"

func write(t *testing.T, root, rel, src string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func scena(t *testing.T) string {
	root := t.TempDir()
	write(t, root, "modules/catalog/catalog.go", "package catalog\n")
	write(t, root, "modules/catalog/internal/db/db.go", "package db\n")
	write(t, root, "modules/ticketing/ticketing.go",
		"package ticketing\nimport (\n\"fmt\"\n\""+mod+"/modules/catalog\"\n)\nvar _ = fmt.Sprint\nvar _ = catalog.X\n")
	write(t, root, "modules/payments/payments.go",
		"package payments\nimport \""+mod+"/modules/ticketing\"\nvar _ = ticketing.X\n")
	return root
}

var rules = Rules{
	"ticketing": {"catalog"},
	"payments":  {},
	"catalog":   {},
}

func TestForbiddenDependencyIsReported(t *testing.T) {
	v, err := Check(scena(t), mod, rules)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 1 || v[0].From != "payments" || v[0].To != "ticketing" {
		t.Fatalf("violations = %+v", v)
	}
}

func TestAllowedAndInternalImportsPass(t *testing.T) {
	root := scena(t)
	write(t, root, "modules/catalog/service.go",
		"package catalog\nimport \""+mod+"/modules/catalog/internal/db\"\nvar _ = db.X\n")
	allow := Rules{"ticketing": {"catalog"}, "payments": {"ticketing"}}
	v, err := Check(root, mod, allow)
	if err != nil || len(v) != 0 {
		t.Fatalf("violations = %+v, err = %v", v, err)
	}
}

func TestUndeclaredModuleHasNoRights(t *testing.T) {
	root := scena(t)
	write(t, root, "modules/marketing/m.go",
		"package marketing\nimport \""+mod+"/modules/catalog\"\nvar _ = catalog.X\n")
	v, _ := Check(root, mod, rules)
	found := false
	for _, x := range v {
		found = found || (x.From == "marketing" && x.To == "catalog")
	}
	if !found {
		t.Fatalf("un module non déclaré doit tout demander : %+v", v)
	}
}

func TestSyntaxErrorIsReturned(t *testing.T) {
	root := t.TempDir()
	write(t, root, "modules/x/x.go", "package x\nimport (")
	if _, err := Check(root, mod, nil); err == nil {
		t.Fatal("erreur de syntaxe ignorée")
	}
}
