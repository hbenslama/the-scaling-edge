// Package static implements the P055 Static Content Hosting pattern from
// the book The Scaling Edge: files are named after their content and
// served from object storage, with a long cache.
// Tested companion code: go test -race ./...
package static

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"regexp"
	"strings"
)

// Fingerprint inserts the content hash into the file name.
func Fingerprint(name string, content []byte) string {
	sum := sha256.Sum256(content)
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	return base + "." + hex.EncodeToString(sum[:])[:8] + ext // ①
}

var hashed = regexp.MustCompile(`\.[0-9a-f]{8}\.[a-z0-9]+$`)

// CacheControl picks the header depending on whether the name is hashed.
func CacheControl(name string) string {
	if hashed.MatchString(name) {
		return "public, max-age=31536000, immutable" // ② one year
	}
	return "no-cache" // ③ index.html: always revalidated
}
