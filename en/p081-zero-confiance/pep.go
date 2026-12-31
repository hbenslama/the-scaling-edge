package zerotrust

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Rule: who can do what, under which conditions. Rules are read
// in order: from the most specific to the broadest.
type Rule struct {
	Method, Prefix string
	Role           string
	Managed, MFA   bool // managed device required, multi-factor required
}

// Decision is the answer of the policy engine, with its reason.
type Decision struct {
	Allow  bool
	Reason string
}

// Decide is the policy engine (PDP): deny by default.
func Decide(rules []Rule, c Claims, method, path string) Decision {
	for _, r := range rules {
		if r.Method != method || !strings.HasPrefix(path, r.Prefix) {
			continue
		}
		switch {
		case !slices.Contains(c.Roles, r.Role):
			return Decision{false, "missing role " + r.Role}
		case r.Managed && c.Device != "managed":
			return Decision{false, "unmanaged device"}
		case r.MFA && !c.MFA:
			return Decision{false, "MFA required"}
		}
		return Decision{true, r.Method + " " + r.Prefix}
	}
	return Decision{false, "no rule"} // ③ deny by default
}

// Entry is one line of the audit log (P090).
type Entry struct {
	Subject, Method, Path, Reason string
	Allow                         bool
}

// PEP is the policy enforcement point placed in front of the resource.
type PEP struct {
	Key      ed25519.PublicKey
	Audience string
	Rules    []Rule
	Audit    func(Entry)
	Now      func() time.Time
}

type ctxKey struct{}

// Wrap checks every request before letting it reach next.
func (p *PEP) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		auth := req.Header.Get("Authorization")
		raw, _ := strings.CutPrefix(auth, "Bearer ")
		c, err := Verify(raw, p.Key, p.Audience, p.Now())
		d := Decision{false, "invalid token"}
		if err == nil {
			d = Decide(p.Rules, c, req.Method, req.URL.Path) // ④ decision
		}
		p.Audit(Entry{c.Subject, req.Method, req.URL.Path, d.Reason, d.Allow})
		switch {
		case err != nil:
			http.Error(w, "authentication required", http.StatusUnauthorized)
		case !d.Allow: // ⑤ refusal with no detail for the caller
			http.Error(w, "access denied", http.StatusForbidden)
		default:
			ctx := context.WithValue(req.Context(), ctxKey{}, c)
			next.ServeHTTP(w, req.WithContext(ctx))
		}
	})
}

// ClaimsFrom gives the business code the identity verified by the PEP.
func ClaimsFrom(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(Claims)
	return c, ok
}
