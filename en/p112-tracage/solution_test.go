package tracing

import (
	"strings"
	"testing"
)

// Solution to the exercise of entry P112. Statement and explanation:
// solutions/, at the root of the repository.

// StartConsumer opens the consumer's span under the producer's.
func StartConsumer(attrs map[string]string, newID func(n int) string) (traceID string, s Span) {
	traceID, parent, err := Parse(attrs["traceparent"])
	if err != nil {
		return newID(32), Span{ID: newID(16)} // missing or damaged header: new trace, never a failure
	}
	return traceID, Span{ID: newID(16), Parent: parent}
}

func TestTraceCrossesTheQueue(t *testing.T) {
	const trace = "4bf92f3577b34da6a3ce929d0e0e4736"
	newID := func(n int) string { return strings.Repeat("a", n) }
	attrs := map[string]string{"traceparent": Traceparent(trace, "00f067aa0ba902b7", true)}
	if id, s := StartConsumer(attrs, newID); id != trace || s.Parent != "00f067aa0ba902b7" || s.ID == s.Parent {
		t.Fatalf("%s %+v", id, s)
	}
	for _, bad := range []map[string]string{nil, {"traceparent": "00-xyz"}} {
		if id, s := StartConsumer(bad, newID); len(id) != 32 || s.Parent != "" {
			t.Fatalf("%s %+v", id, s)
		}
	}
}
