package acl

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fake map[string]LegacyTicket

func (f fake) Ticket(_ context.Context, n string) (LegacyTicket, error) {
	t, ok := f[n]
	if !ok {
		return LegacyTicket{}, errors.New("404")
	}
	return t, nil
}

func TestAdapter(t *testing.T) {
	good := LegacyTicket{"BT-1", "R", "4500", "12/03/2027 20:30"}
	a := Adapter{fake{
		"BT-1": good,
		"BT-2": {"BT-2", "Z", "4500", good.ShowDt},
		"BT-3": {"BT-3", "A", "45,00", good.ShowDt},
		"BT-4": {"BT-4", "A", "4500", "2027-03-12"},
		"BT-5": {"BT-5", "A", "-1", good.ShowDt},
	}}
	got, err := a.Ticket(context.Background(), "BT-1")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2027, 3, 12, 19, 30, 0, 0, time.UTC)
	if got.Status != Refunded || got.PriceCts != 4500 || !got.StartsAt.Equal(want) {
		t.Fatalf("got %+v", got)
	}
	for _, id := range []string{"BT-2", "BT-3", "BT-4", "BT-5"} {
		if _, err := a.Ticket(context.Background(), id); !errors.Is(err, ErrLegacyData) {
			t.Errorf("%s: err = %v", id, err)
		}
	}
	if _, err := a.Ticket(context.Background(), "BT-9"); err == nil || errors.Is(err, ErrLegacyData) {
		t.Errorf("network error misclassified: %v", err)
	}
}

func TestSummerTime(t *testing.T) {
	a := Adapter{fake{"BT-6": {"BT-6", "A", "1000", "01/07/2027 21:00"}}}
	got, _ := a.Ticket(context.Background(), "BT-6")
	if got.StartsAt.Hour() != 19 {
		t.Fatalf("daylight saving time: %v", got.StartsAt)
	}
}
