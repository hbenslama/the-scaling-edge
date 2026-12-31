package edge

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Solution to the exercise of entry P060. Statement and explanation:
// solutions/, at the root of the repository.

// Guard verifies signature and expiry at the edge, with the public key only.
func Guard(pub ed25519.PublicKey, now time.Time, r Request) Response {
	if !strings.HasPrefix(r.Path, "/api/") {
		return Handle(r)
	}
	payload, sig, _ := strings.Cut(r.Token, ".")
	raw, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !ed25519.Verify(pub, []byte(payload), raw) {
		return Response{Status: 401} // the origin is not contacted
	}
	exp, err := strconv.ParseInt(payload[strings.LastIndex(payload, ":")+1:], 10, 64)
	if err != nil || now.Unix() >= exp {
		return Response{Status: 401}
	}
	return Handle(r)
}

func TestEdgeRejectsForgedTokens(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	_, other, _ := ed25519.GenerateKey(nil)
	now := time.Unix(1000, 0)
	token := func(k ed25519.PrivateKey, exp int64) string {
		p := fmt.Sprintf("alice:%d", exp)
		return p + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(k, []byte(p)))
	}
	for name, c := range map[string]struct {
		token  string
		status int
	}{
		"valid": {token(priv, 2000), 200}, "expired": {token(priv, 999), 401},
		"other key": {token(other, 2000), 401}, "empty": {"", 401},
		"extended by hand": {strings.Replace(token(priv, 999), "999", "9999", 1), 401},
	} {
		got := Guard(pub, now, Request{Path: "/api/orders", Token: c.token})
		if got.Status != c.status || got.Origin != (c.status == 200) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
