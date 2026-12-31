package logs

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

// Solution to the exercise of entry P111. Statement and explanation:
// solutions/, at the root of the repository.

// Message : the ID travels in the attributes, never in the business body.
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

// Consume puts the ID back into the context before calling the business code.
func Consume(ctx context.Context, m Message, newID func() string, fn func(context.Context, string)) {
	id := m.Attrs["request_id"]
	if id == "" {
		id = newID() // old message, or one from elsewhere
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
