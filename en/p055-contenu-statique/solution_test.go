package static

import (
	"encoding/json"
	"fmt"
	"testing"
)

// Solution to the exercise of entry P055. Statement and explanation:
// solutions/, at the root of the repository.

// Manifest maps each original name to its fingerprinted name.
func Manifest(files map[string][]byte) ([]byte, error) {
	m := map[string]string{}
	for name, content := range files {
		m[name] = Fingerprint(name, content)
	}
	return json.MarshalIndent(m, "", "  ") // sorted keys: same content, same file
}

// Asset fails on an unknown name, instead of publishing a broken link.
func Asset(manifest map[string]string, name string) (string, error) {
	if h, ok := manifest[name]; ok {
		return "/static/" + h, nil
	}
	return "", fmt.Errorf("static: missing from the manifest: %q", name)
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
		t.Fatal("content changed, name unchanged")
	}
	if _, err := Asset(m, "logo.svg"); err == nil {
		t.Fatal("logo.svg")
	}
}
