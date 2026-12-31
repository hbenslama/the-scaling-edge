package zerotrust

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var (
	pub, priv, _ = ed25519.GenerateKey(nil)
	now          = time.Date(2026, 11, 4, 10, 0, 0, 0, time.UTC)
)

func sign(t *testing.T, alg string, c Claims, key ed25519.PrivateKey) string {
	t.Helper()
	enc := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return base64.RawURLEncoding.EncodeToString(b)
	}
	head := enc(map[string]string{"alg": alg, "typ": "JWT"}) + "." + enc(c)
	return head + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(key, []byte(head)))
}

func agent(device string, mfa bool) Claims {
	return Claims{Subject: "agent-42", Audience: "backoffice", Expiry: now.Add(10 * time.Minute).Unix(),
		Roles: []string{"support"}, Device: device, MFA: mfa}
}

var rules = []Rule{
	{Method: "POST", Prefix: "/refunds", Role: "support", Managed: true, MFA: true},
	{Method: "GET", Prefix: "/orders", Role: "support"},
}

func serve(t *testing.T, method, path, token string) (int, []Entry) {
	t.Helper()
	var log []Entry
	p := &PEP{Key: pub, Audience: "backoffice", Rules: rules,
		Audit: func(e Entry) { log = append(log, e) }, Now: func() time.Time { return now }}
	h := p.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, ok := ClaimsFrom(r.Context()); !ok || c.Subject != "agent-42" {
			t.Fatal("identité absente du contexte")
		}
	}))
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, log
}

func TestAllowedRequest(t *testing.T) {
	code, log := serve(t, "POST", "/refunds/77", sign(t, "EdDSA", agent("managed", true), priv))
	if code != 200 || len(log) != 1 || !log[0].Allow {
		t.Fatalf("code = %d, journal = %+v", code, log)
	}
}

func TestInvalidTokens(t *testing.T) {
	_, other, _ := ed25519.GenerateKey(nil)
	expired := agent("managed", true)
	expired.Expiry = now.Unix()
	wrongAud := agent("managed", true)
	wrongAud.Audience = "autre-service"
	good := sign(t, "EdDSA", agent("managed", true), priv)
	parts := strings.Split(good, ".")
	elevated := agent("managed", true)
	elevated.Roles = []string{"support", "admin"}
	tampered := parts[0] + "." + strings.Split(sign(t, "EdDSA", elevated, priv), ".")[1] + "." + parts[2]

	cases := map[string]string{
		"absent":               "",
		"alg none":             sign(t, "none", agent("managed", true), priv),
		"autre clé":            sign(t, "EdDSA", agent("managed", true), other),
		"contenu modifié":      tampered,
		"expiré":               sign(t, "EdDSA", expired, priv),
		"mauvais destinataire": sign(t, "EdDSA", wrongAud, priv),
		"format":               "abc.def",
	}
	for name, tok := range cases {
		if code, log := serve(t, "GET", "/orders/1", tok); code != 401 || log[0].Allow {
			t.Errorf("%s : code = %d, journal = %+v", name, code, log)
		}
	}
}

func TestPolicyDenials(t *testing.T) {
	cases := []struct {
		name, method, path, reason string
		c                          Claims
	}{
		{"appareil personnel", "POST", "/refunds/77", "appareil non géré", agent("unmanaged", true)},
		{"sans double facteur", "POST", "/refunds/77", "double facteur exigé", agent("managed", false)},
		{"route inconnue", "DELETE", "/orders/1", "aucune règle", agent("managed", true)},
	}
	for _, tc := range cases {
		code, log := serve(t, tc.method, tc.path, sign(t, "EdDSA", tc.c, priv))
		if code != 403 || log[0].Reason != tc.reason {
			t.Errorf("%s : code = %d, raison = %q", tc.name, code, log[0].Reason)
		}
	}
}

func TestMissingRole(t *testing.T) {
	c := agent("managed", true)
	c.Roles = []string{"marketing"}
	if d := Decide(rules, c, "GET", "/orders/1"); d.Allow || d.Reason != "rôle support manquant" {
		t.Fatalf("décision = %+v", d)
	}
}

func TestReadDoesNotRequireManagedDevice(t *testing.T) {
	code, _ := serve(t, "GET", "/orders/1", sign(t, "EdDSA", agent("unmanaged", false), priv))
	if code != 200 {
		t.Fatalf("code = %d, attendu 200", code)
	}
}
