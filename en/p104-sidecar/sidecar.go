// Package sidecar implements the P104 Sidecar pattern from the book The
// Scaling Edge: a proxy deployed next to each service adds the request ID,
// the maximum duration and the log, whatever the language of the service.
// Tested companion code: go test -race ./...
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

// New places the sidecar in front of the local application.
func New(app *url.URL, timeout time.Duration, log io.Writer) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(app)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request,
		err error) {
		code := http.StatusBadGateway
		if errors.Is(err, context.DeadlineExceeded) {
			code = http.StatusGatewayTimeout // ④ timeout exceeded: 504
		}
		w.WriteHeader(code)
	}
	var seq atomic.Int64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" { // ① the sidecar creates the ID
			id = "req-" + strconv.FormatInt(seq.Add(1), 10)
			r.Header.Set("X-Request-Id", id)
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout) // ②
		defer cancel()
		rec := &status{ResponseWriter: w, code: http.StatusOK}
		proxy.ServeHTTP(rec, r.WithContext(ctx))
		fmt.Fprintf(log, "id=%s method=%s path=%s status=%d\n",
			id, r.Method, r.URL.Path, rec.code) // ③ a single format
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
