package zerotrust

import (
	"strconv"
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P081. Énoncé et explication :
// corriges/, à la racine du dépôt.

// DecideWithRisk ajoute le risque après les règles : il restreint, il n'accorde jamais.
// risk vient d'une revendication signée du jeton : "low", "medium" ou "high".
func DecideWithRisk(rules []Rule, c Claims, risk, method, path string) Decision {
	d := Decide(rules, c, method, path)
	if d.Allow && strings.HasPrefix(path, "/refunds") && risk != "low" {
		return Decision{false, "risk " + strconv.Quote(risk)} // absent ou inconnu : refusé aussi
	}
	return d
}

func TestRefundsNeedLowRisk(t *testing.T) {
	rules := []Rule{
		{Method: "POST", Prefix: "/refunds", Role: "support", Managed: true, MFA: true},
		{Method: "GET", Prefix: "/orders", Role: "support"},
	}
	agent := Claims{Subject: "agent-17", Roles: []string{"support"}, Device: "managed", MFA: true}
	for _, c := range []struct {
		risk, method, path string
		allow              bool
	}{
		{"low", "POST", "/refunds/77", true},
		{"medium", "POST", "/refunds/77", false},
		{"high", "POST", "/refunds/77", false},
		{"", "POST", "/refunds/77", false},
		{"medium", "GET", "/orders/1", true}, // la lecture reste possible
	} {
		if d := DecideWithRisk(rules, agent, c.risk, c.method, c.path); d.Allow != c.allow {
			t.Errorf("%+v: %+v", c, d)
		}
	}
	agent.MFA = false
	if DecideWithRisk(rules, agent, "low", "POST", "/refunds/77").Allow {
		t.Error("un risque faible ne remplace pas le double facteur")
	}
}
