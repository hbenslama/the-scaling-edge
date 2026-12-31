package static

import (
	"encoding/json"
	"fmt"
	"testing"
)

// Corrigé de l'exercice de la fiche P055. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Manifest associe chaque nom d'origine à son nom avec empreinte.
func Manifest(files map[string][]byte) ([]byte, error) {
	m := map[string]string{}
	for name, content := range files {
		m[name] = Fingerprint(name, content)
	}
	return json.MarshalIndent(m, "", "  ") // clés triées : même contenu, même fichier
}

// Asset échoue sur un nom inconnu, au lieu de publier un lien cassé.
func Asset(manifest map[string]string, name string) (string, error) {
	if h, ok := manifest[name]; ok {
		return "/static/" + h, nil
	}
	return "", fmt.Errorf("static: absent du manifeste: %q", name)
}

func TestManifest(t *testing.T) {
	files := map[string][]byte{"css/site.css": []byte("a{}"), "app.js": []byte("1")}
	raw, err := Manifest(files)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	before, err := Asset(m, "css/site.css")
	if err != nil || !hashed.MatchString(before) {
		t.Fatal(before, err)
	}
	files["css/site.css"] = []byte("b{}")
	raw, _ = Manifest(files)
	json.Unmarshal(raw, &m)
	if after, _ := Asset(m, "css/site.css"); after == before {
		t.Fatal("contenu changé, nom inchangé")
	}
	if _, err := Asset(m, "logo.svg"); err == nil {
		t.Fatal("logo.svg")
	}
}
