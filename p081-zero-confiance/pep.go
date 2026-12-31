package zerotrust

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Rule : qui peut faire quoi, à quelles conditions. Les règles sont lues
// dans l'ordre : de la plus précise à la plus large.
type Rule struct {
	Method, Prefix string
	Role           string
	Managed, MFA   bool // appareil géré exigé, double facteur exigé
}

// Decision est la réponse du moteur de politique, avec sa raison.
type Decision struct {
	Allow  bool
	Reason string
}

// Decide est le moteur de politique (PDP) : refus par défaut.
func Decide(rules []Rule, c Claims, method, path string) Decision {
	for _, r := range rules {
		if r.Method != method || !strings.HasPrefix(path, r.Prefix) {
			continue
		}
		switch {
		case !slices.Contains(c.Roles, r.Role):
			return Decision{false, "rôle " + r.Role + " manquant"}
		case r.Managed && c.Device != "managed":
			return Decision{false, "appareil non géré"}
		case r.MFA && !c.MFA:
			return Decision{false, "double facteur exigé"}
		}
		return Decision{true, r.Method + " " + r.Prefix}
	}
	return Decision{false, "aucune règle"} // ③ refus par défaut
}

// Entry est une ligne du journal d'audit (P090).
type Entry struct {
	Subject, Method, Path, Reason string
	Allow                         bool
}

// PEP est le point d'application de politique placé devant la ressource.
type PEP struct {
	Key      ed25519.PublicKey
	Audience string
	Rules    []Rule
	Audit    func(Entry)
	Now      func() time.Time
}

type ctxKey struct{}

// Wrap vérifie chaque requête avant de la laisser atteindre next.
func (p *PEP) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		auth := req.Header.Get("Authorization")
		raw, _ := strings.CutPrefix(auth, "Bearer ")
		c, err := Verify(raw, p.Key, p.Audience, p.Now())
		d := Decision{false, "jeton invalide"}
		if err == nil {
			d = Decide(p.Rules, c, req.Method, req.URL.Path) // ④ décision
		}
		p.Audit(Entry{c.Subject, req.Method, req.URL.Path, d.Reason, d.Allow})
		switch {
		case err != nil:
			http.Error(w, "authentification requise", http.StatusUnauthorized)
		case !d.Allow: // ⑤ refus sans détail pour l'appelant
			http.Error(w, "accès refusé", http.StatusForbidden)
		default:
			ctx := context.WithValue(req.Context(), ctxKey{}, c)
			next.ServeHTTP(w, req.WithContext(ctx))
		}
	})
}

// ClaimsFrom rend au code métier l'identité vérifiée par le PEP.
func ClaimsFrom(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(Claims)
	return c, ok
}
