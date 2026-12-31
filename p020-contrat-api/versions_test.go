package versioning

import (
	"errors"
	"reflect"
	"testing"
)

func latest() map[string]any {
	return map[string]any{
		"id":    "e42",
		"venue": "Olympia",
		"price": map[string]any{"amount": 3950, "currency": "EUR"},
	}
}

func TestRender(t *testing.T) {
	cases := map[string]map[string]any{
		"2026-09-15": latest(),
		"2026-03-01": {"id": "e42", "venue_name": "Olympia",
			"price": map[string]any{"amount": 3950, "currency": "EUR"}},
		"2025-11-01": {"id": "e42", "venue_name": "Olympia", "price": 3950},
	}
	for v, want := range cases {
		got, err := Render(latest(), v, Changes, Known)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s : %v %v", v, got, err)
		}
	}
}

func TestOriginalUntouched(t *testing.T) {
	b := latest()
	Render(b, "2025-11-01", Changes, Known)
	if _, ok := b["venue"]; !ok {
		t.Fatal("la réponse source a été modifiée")
	}
}

func TestUnknown(t *testing.T) {
	if _, err := Render(latest(), "2024-01-01", Changes, Known); !errors.Is(err, ErrUnknownVersion) {
		t.Fatal(err)
	}
}
