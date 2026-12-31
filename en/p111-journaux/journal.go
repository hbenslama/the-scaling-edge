// Package logs implements the P111 Structured and Correlated Logs
// pattern from the book The Scaling Edge: each line is a JSON object
// carrying the request ID, without the business code having to pass it by
// hand.
// Tested companion code: go test -race ./...
package logs

import (
	"context"
	"log/slog"
	"net/http"
)

type ctxKey struct{}

// WithRequestID stores the ID in the context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// Handler adds request_id to every line written with a context.
type Handler struct{ slog.Handler }

func (h Handler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(ctxKey{}).(string); ok {
		r.AddAttrs(slog.String("request_id", id)) // ① correlation
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs keeps the wrapper when log.With(...) is used.
func (h Handler) WithAttrs(a []slog.Attr) slog.Handler {
	return Handler{h.Handler.WithAttrs(a)}
}

// WithGroup, likewise.
func (h Handler) WithGroup(name string) slog.Handler {
	return Handler{h.Handler.WithGroup(name)}
}

// Middleware reuses the ID received, or creates one.
func Middleware(next http.Handler, newID func() string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = newID() // ② the first service creates it
		}
		w.Header().Set("X-Request-Id", id) // ③ returned to the client
		next.ServeHTTP(w, r.WithContext(WithRequestID(r.Context(), id)))
	})
}
