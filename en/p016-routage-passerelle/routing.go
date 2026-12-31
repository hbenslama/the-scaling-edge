// Package routing implements the P016 Gateway Routing pattern from the
// book The Scaling Edge: a table of rules sends each request to the right
// service, and to the right version, without the client knowing.
// Tested companion code: go test -race ./...
package routing

import (
	"net/http"
	"strings"
)

// Rule: conditions on the request, and the service that receives it.
type Rule struct {
	Host   string // empty: every host
	Prefix string
	Header string // optional: header to test...
	Value  string // ... and its expected value
	Strip  bool   // strip the prefix before forwarding
	Target http.Handler
}

// Router applies the first matching rule, in order.
type Router []Rule

func (rt Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for _, rule := range rt { // ① table order is priority
		if rule.Host != "" && rule.Host != r.Host {
			continue
		}
		if !strings.HasPrefix(r.URL.Path, rule.Prefix) {
			continue
		}
		if rule.Header != "" && r.Header.Get(rule.Header) != rule.Value {
			continue // ② version chosen by header
		}
		if rule.Strip { // ③ the service ignores the public path
			r = r.Clone(r.Context())
			r.URL.Path = "/" + strings.TrimPrefix(
				strings.TrimPrefix(r.URL.Path, rule.Prefix), "/")
		}
		rule.Target.ServeHTTP(w, r)
		return
	}
	http.NotFound(w, r) // ④ nothing implicit
}
