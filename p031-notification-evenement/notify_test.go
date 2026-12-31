package notify

import (
	"context"
	"errors"
	"testing"
)

func TestOutOfOrderStillLatest(t *testing.T) {
	current := Order{"cmd-81", "paid", 3}
	fetch := func(context.Context, string) (Order, error) { return current, nil }
	var got []string
	h := Handler(fetch, func(o Order) { got = append(got, o.Status) })
	h(context.Background(), Notification{"e3", "order.updated", "orders/cmd-81"})
	h(context.Background(), Notification{"e2", "order.updated", "orders/cmd-81"})
	h(context.Background(), Notification{"e3", "order.updated", "orders/cmd-81"})
	if len(got) != 2 || got[0] != "paid" || got[1] != "paid" {
		t.Fatal(got)
	}
}

func TestFetchError(t *testing.T) {
	h := Handler(func(context.Context, string) (Order, error) { return Order{}, errors.New("down") },
		func(Order) { t.Fatal("ne doit pas agir") })
	if h(context.Background(), Notification{ID: "e1"}) == nil {
		t.Fatal("erreur attendue")
	}
}
