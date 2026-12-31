package journaux

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P111. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Message : l'identifiant voyage dans les attributs, jamais dans le corps métier.
type Message struct {
	Attrs map[string]string
	Body  string
}

func Publish(ctx context.Context, body string) Message {
	m := Message{Attrs: map[string]string{}, Body: body}
	if id, ok := ctx.Value(ctxKey{}).(string); ok {
		m.Attrs["request_id"] = id
	}
	return m
}

// Consume remet l'identifiant dans le contexte avant d'appeler le code métier.
func Consume(ctx context.Context, m Message, newID func() string, fn func(context.Context, string)) {
	id := m.Attrs["request_id"]
	if id == "" {
		id = newID() // message ancien ou venu d'ailleurs
	}
	fn(WithRequestID(ctx, id), m.Body)
}

func TestIDCrossesTheQueue(t *testing.T) {
	var out bytes.Buffer
	log := slog.New(Handler{slog.NewJSONHandler(&out, nil)})
	m := Publish(WithRequestID(context.Background(), "r-7f3a"), "ord-81")
	Consume(context.Background(), m, func() string { return "new" }, func(ctx context.Context, body string) {
		log.InfoContext(ctx, "ticket sent", "order", body)
	})
	if s := out.String(); !strings.Contains(s, `"request_id":"r-7f3a"`) || !strings.Contains(s, "ord-81") {
		t.Fatal(s)
	}
	out.Reset()
	Consume(context.Background(), Message{Body: "x"}, func() string { return "new" }, func(ctx context.Context, _ string) {
		log.InfoContext(ctx, "ticket sent")
	})
	if !strings.Contains(out.String(), `"request_id":"new"`) {
		t.Fatal(out.String())
	}
}
