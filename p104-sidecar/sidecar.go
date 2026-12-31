// Package sidecar implémente le pattern P104 Side-car du livre
// The Scaling Edge : un proxy déployé à côté de chaque service ajoute
// identifiant de requête, délai maximal et journal, quel que soit le
// langage du service.
// Code compagnon testé : go test -race ./...
package sidecar

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"sync/atomic"
	"time"
)

// New place le side-car devant l'application locale.
func New(app *url.URL, timeout time.Duration, log io.Writer) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(app)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request,
		err error) {
		code := http.StatusBadGateway
		if errors.Is(err, context.DeadlineExceeded) {
			code = http.StatusGatewayTimeout // ④ délai dépassé : 504
		}
		w.WriteHeader(code)
	}
	var seq atomic.Int64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" { // ① le side-car crée l'identifiant
			id = "req-" + strconv.FormatInt(seq.Add(1), 10)
			r.Header.Set("X-Request-Id", id)
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout) // ②
		defer cancel()
		rec := &status{ResponseWriter: w, code: http.StatusOK}
		proxy.ServeHTTP(rec, r.WithContext(ctx))
		fmt.Fprintf(log, "id=%s méthode=%s chemin=%s statut=%d\n",
			id, r.Method, r.URL.Path, rec.code) // ③ un seul format
	})
}

type status struct {
	http.ResponseWriter
	code int
}

func (s *status) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}
