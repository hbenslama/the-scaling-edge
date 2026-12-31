package oidc

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P082. Énoncé et explication :
// corriges/, à la racine du dépôt.

// RequireRole lit les rôles du jeton, une fois sa signature vérifiée.
func (v Verifier) RequireRole(token, role string, now time.Time) (Claims, error) {
	c, err := v.Verify(token, now)
	if err != nil {
		return Claims{}, err // 401
	}
	var extra struct{ Roles []string }
	body, _ := b64(strings.Split(token, ".")[1])
	if json.Unmarshal(body, &extra) != nil || !slices.Contains(extra.Roles, role) {
		return Claims{}, ErrRole // 403
	}
	return c, nil
}

var ErrRole = errors.New("oidc: rôle requis absent")

func TestBackOfficeRole(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	now := time.Unix(1_000, 0)
	v := Verifier{Issuer: "https://login.scena.app", Audience: "backoffice", Keys: map[string]ed25519.PublicKey{"k1": pub}}
	token := func(roles string) string {
		enc := base64.RawURLEncoding.EncodeToString
		s := enc([]byte(`{"alg":"EdDSA","kid":"k1"}`)) + "." +
			enc([]byte(`{"iss":"https://login.scena.app","sub":"lea","aud":["backoffice"],"exp":2000,"roles":`+roles+`}`))
		return s + "." + enc(ed25519.Sign(priv, []byte(s)))
	}
	if c, err := v.RequireRole(token(`["support"]`), "support", now); err != nil || c.Sub != "lea" {
		t.Fatal(err)
	}
	for _, roles := range []string{`["sales"]`, `[]`, `null`, `"support"`} {
		if _, err := v.RequireRole(token(roles), "support", now); !errors.Is(err, ErrRole) {
			t.Errorf("%s: %v", roles, err)
		}
	}
	if _, err := v.RequireRole(token(`["support"]`)+"x", "support", now); err == nil || errors.Is(err, ErrRole) {
		t.Errorf("la signature passe avant le rôle: %v", err)
	}
}
