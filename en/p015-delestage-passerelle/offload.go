// Package offload implements the P015 Gateway Offloading pattern from the
// book The Scaling Edge: the common functions (address filtering,
// forwarded headers, compression) are done once, in front of every
// service.
// Tested companion code: go test -race ./...
package offload

import (
	"compress/gzip"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Middleware wraps an HTTP handler.
type Middleware func(http.Handler) http.Handler

// Chain applies the middlewares in the order they are listed.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// AllowCIDR rejects addresses outside the allowed ranges.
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
				if err == nil && n.Contains(ip) { // ① real address
					next.ServeHTTP(w, r)
					return
				}
			}
			http.Error(w, "forbidden", http.StatusForbidden)
		})
	}
}

// Forwarded passes on to the service what the gateway saw of the client.
func Forwarded(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		r = r.Clone(r.Context())
		r.Header.Set("X-Forwarded-For", host) // ② overwritten, never appended
		r.Header.Set("X-Forwarded-Proto", "https")
		next.ServeHTTP(w, r)
	})
}

type gzipWriter struct {
	http.ResponseWriter
	z *gzip.Writer
}

func (g gzipWriter) Write(b []byte) (int, error) { return g.z.Write(b) }

// Gzip compresses the response if the client accepts it.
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
