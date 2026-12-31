package oidc_test

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p082-identite-federee"
)

func sign(priv ed25519.PrivateKey, kid string, c oidc.Claims) string {
	enc := base64.RawURLEncoding.EncodeToString
	h, _ := json.Marshal(map[string]string{"alg": "EdDSA", "kid": kid})
	b, _ := json.Marshal(c)
	in := enc(h) + "." + enc(b)
	return in + "." + enc(ed25519.Sign(priv, []byte(in)))
}

func Example() {
	idp := ed25519.NewKeyFromSeed(make([]byte, 32)) // fournisseur
	other := ed25519.NewKeyFromSeed([]byte(fmt.Sprintf("%032d", 7)))
	pub := idp.Public().(ed25519.PublicKey)
	now := time.Unix(1_800_000_000, 0)
	v := oidc.Verifier{
		Issuer: "https://id.scena.fr", Audience: "api-commandes",
		Keys: map[string]ed25519.PublicKey{"k1": pub},
		Skew: 30 * time.Second,
	}
	ok := oidc.Claims{
		Iss: v.Issuer, Sub: "alice", Aud: []string{"api-commandes"},
		Exp: now.Add(5 * time.Minute).Unix(),
	}

	c, err := v.Verify(sign(idp, "k1", ok), now)
	fmt.Println(c.Sub, err)
	_, err = v.Verify(sign(other, "k1", ok), now)
	fmt.Println(err)
	wrong := ok
	wrong.Aud = []string{"api-remboursements"}
	_, err = v.Verify(sign(idp, "k1", wrong), now)
	fmt.Println(err)
	_, err = v.Verify(sign(idp, "k1", ok), now.Add(10*time.Minute))
	fmt.Println(err)
	fmt.Println(oidc.Challenge("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"))
	// Output:
	// alice <nil>
	// signature invalide
	// jeton non destiné à cette API
	// jeton expiré
	// E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM
}
