// Package static implémente le pattern P055 Hébergement de contenu
// statique du livre The Scaling Edge : les fichiers sont nommés d'après
// leur contenu et servis depuis un stockage objet, avec un cache long.
// Code compagnon testé : go test -race ./...
package static

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"regexp"
	"strings"
)

// Fingerprint insère l'empreinte du contenu dans le nom du fichier.
func Fingerprint(name string, content []byte) string {
	sum := sha256.Sum256(content)
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	return base + "." + hex.EncodeToString(sum[:])[:8] + ext // ①
}

var hashed = regexp.MustCompile(`\.[0-9a-f]{8}\.[a-z0-9]+$`)

// CacheControl choisit l'en-tête selon que le nom porte une empreinte.
func CacheControl(name string) string {
	if hashed.MatchString(name) {
		return "public, max-age=31536000, immutable" // ② un an
	}
	return "no-cache" // ③ index.html : toujours revalidé
}
