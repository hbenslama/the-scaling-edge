// Package journaux implémente le pattern P111 Journaux structurés et
// corrélés du livre The Scaling Edge : chaque ligne est un objet JSON
// qui porte l'identifiant de la requête, sans que le code métier ait à
// le passer à la main.
// Code compagnon testé : go test -race ./...
package journaux

import (
	"context"
	"log/slog"
	"net/http"
)

type ctxKey struct{}

// WithRequestID range l'identifiant dans le contexte.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// Handler ajoute request_id à chaque ligne écrite avec un contexte.
type Handler struct{ slog.Handler }

func (h Handler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(ctxKey{}).(string); ok {
		r.AddAttrs(slog.String("request_id", id)) // ① corrélation
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs garde l'enveloppe quand on écrit log.With(...).
func (h Handler) WithAttrs(a []slog.Attr) slog.Handler {
	return Handler{h.Handler.WithAttrs(a)}
}

// WithGroup, de même.
func (h Handler) WithGroup(name string) slog.Handler {
	return Handler{h.Handler.WithGroup(name)}
}

// Middleware reprend l'identifiant reçu, ou en crée un.
func Middleware(next http.Handler, newID func() string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = newID() // ② le premier service le crée
		}
		w.Header().Set("X-Request-Id", id) // ③ rendu au client
		next.ServeHTTP(w, r.WithContext(WithRequestID(r.Context(), id)))
	})
}
