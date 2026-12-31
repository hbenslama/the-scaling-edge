package choreo

import (
	"reflect"
	"testing"
)

func TestHappyAndCompensation(t *testing.T) {
	b := NewBus()
	Wire(b, func(o string) bool { return o == "ok" })
	b.Publish(Event{"order.placed", "ok"})
	b.Drain()
	want := []string{"order.placed", "seats.reserved", "payment.succeeded", "tickets.issued"}
	if !reflect.DeepEqual(b.Trace, want) {
		t.Fatal(b.Trace)
	}
	b.Trace = nil
	b.Publish(Event{"order.placed", "ko"})
	b.Drain()
	want = []string{"order.placed", "seats.reserved", "payment.failed", "seats.released"}
	if !reflect.DeepEqual(b.Trace, want) {
		t.Fatal(b.Trace)
	}
}
