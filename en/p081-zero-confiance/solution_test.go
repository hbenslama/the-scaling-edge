package zerotrust

import (
	"strconv"
	"strings"
	"testing"
)

// Solution to the exercise of entry P081. Statement and explanation:
// solutions/, at the root of the repository.

// DecideWithRisk adds the risk after the rules: it restricts, it never grants.
// risk comes from a signed claim in the token: "low", "medium" or "high".
func DecideWithRisk(rules []Rule, c Claims, risk, method, path string) Decision {
	d := Decide(rules, c, method, path)
	if d.Allow && strings.HasPrefix(path, "/refunds") && risk != "low" {
		return Decision{false, "risk " + strconv.Quote(risk)} // missing or unknown: refused too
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
		{"medium", "GET", "/orders/1", true}, // reading stays possible
	} {
		if d := DecideWithRisk(rules, agent, c.risk, c.method, c.path); d.Allow != c.allow {
			t.Errorf("%+v: %+v", c, d)
		}
	}
	agent.MFA = false
	if DecideWithRisk(rules, agent, "low", "POST", "/refunds/77").Allow {
		t.Error("a low risk does not replace multi-factor")
	}
}
