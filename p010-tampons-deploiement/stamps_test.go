package stamps

import (
	"errors"
	"reflect"
	"testing"
)

var catalog = []Stamp{
	{ID: "eu-1", Region: "eu-west", Ring: 0, Tenants: 90, Max: 100},
	{ID: "eu-2", Region: "eu-west", Ring: 1, Tenants: 40, Max: 100},
	{ID: "ca-1", Region: "ca-central", Ring: 1, Tenants: 10, Max: 50},
	{ID: "opera", Region: "eu-west", Ring: 2, Dedicated: "opera-paris", Max: 1},
}

func TestChoose(t *testing.T) {
	cases := []struct {
		req  Request
		want string
		err  error
	}{
		{Request{"theatre", []string{"eu-west"}}, "eu-2", nil},
		{Request{"festival-qc", []string{"ca-central"}}, "ca-1", nil},
		{Request{"opera-paris", []string{"eu-west"}}, "opera", nil},
		{Request{"club-dubai", []string{"me-central"}}, "", ErrNoStamp},
	}
	for _, c := range cases {
		s, err := Choose(catalog, c.req)
		if !errors.Is(err, c.err) || s.ID != c.want {
			t.Errorf("%s: %q, %v", c.req.Tenant, s.ID, err)
		}
	}
}

func TestFullStampIsSkipped(t *testing.T) {
	full := []Stamp{{ID: "eu-1", Region: "eu-west", Tenants: 100, Max: 100}}
	if _, err := Choose(full, Request{"x", []string{"eu-west"}}); err == nil {
		t.Fatal("tampon plein choisi")
	}
}

func TestWaves(t *testing.T) {
	got := Waves(catalog)
	want := [][]string{{"eu-1"}, {"eu-2", "ca-1"}, {"opera"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
