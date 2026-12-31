// Package offload implémente le pattern P015 Délestage par passerelle du
// livre The Scaling Edge : les fonctions communes (filtrage d'adresses,
// en-têtes transmis, compression) sont faites une fois, devant tous les
// services. Code compagnon testé : go test -race ./...
package offload

import (
	"compress/gzip"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Middleware enveloppe un gestionnaire HTTP.
type Middleware func(http.Handler) http.Handler

// Chain applique les middlewares dans l'ordre où ils sont listés.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// AllowCIDR refuse les adresses hors des plages autorisées.
func AllowCIDR(cidrs ...string) Middleware {
	var nets []netip.Prefix
	for _, c := range cidrs {
		nets = append(nets, netip.MustParsePrefix(c))
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host, _, _ := net.SplitHostPort(r.RemoteAddr)
			ip, err := netip.ParseAddr(host)
			for _, n := range nets {
				if err == nil && n.Contains(ip) { // ① adresse réelle
					next.ServeHTTP(w, r)
					return
				}
			}
			http.Error(w, "interdit", http.StatusForbidden)
		})
	}
}

// Forwarded transmet au service ce que la passerelle a vu du client.
func Forwarded(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		r = r.Clone(r.Context())
		r.Header.Set("X-Forwarded-For", host) // ② écrasé, jamais ajouté
		r.Header.Set("X-Forwarded-Proto", "https")
		next.ServeHTTP(w, r)
	})
}

type gzipWriter struct {
	http.ResponseWriter
	z *gzip.Writer
}

func (g gzipWriter) Write(b []byte) (int, error) { return g.z.Write(b) }

// Gzip compresse la réponse si le client l'accepte.
func Gzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip") // ③
		w.Header().Add("Vary", "Accept-Encoding")
		z := gzip.NewWriter(w)
		defer z.Close()
		next.ServeHTTP(gzipWriter{w, z}, r)
	})
}
