package acl

import (
	"errors"
	"testing"
)

func TestToShow(t *testing.T) {
	ok := CatalogEvent{ID: "e1", Title: "Jazz", StartsAt: "2027-03-12T20:30:00+01:00", Capacity: 800}
	cases := []struct {
		name    string
		in      CatalogEvent
		wantErr bool
	}{
		{"valide", ok, false},
		{"date illisible", CatalogEvent{ID: "e2", StartsAt: "12/03", Capacity: 10}, true},
		{"jauge nulle", CatalogEvent{ID: "e3", StartsAt: ok.StartsAt}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, err := ToShow(c.in)
			if c.wantErr {
				if !errors.Is(err, ErrUnsellable) {
					t.Fatalf("err = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if s.ShowID != "show-e1" || s.EventRef != "e1" || s.SeatsLeft != 800 {
				t.Fatalf("show = %+v", s)
			}
			if s.Opens.Hour() != 19 || s.Opens.Location().String() != "UTC" {
				t.Fatalf("heure non normalisée : %v", s.Opens)
			}
		})
	}
}
