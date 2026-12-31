package bff

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type fake struct {
	seats       int
	failEvent   bool
	failSimilar bool
}

func (f fake) Event(context.Context, string) (Event, error) {
	if f.failEvent {
		return Event{}, errors.New("down")
	}
	return Event{ID: "e1", Title: "Nuit du jazz", Venue: "Olympia",
		PriceCts: 3950, Description: strings.Repeat("x", 5000)}, nil
}
func (f fake) SeatsLeft(context.Context, string) (int, error) { return f.seats, nil }
func (f fake) Similar(context.Context, string) ([]string, error) {
	if f.failSimilar {
		return nil, errors.New("down")
	}
	return []string{"e2", "e3"}, nil
}

func TestCard(t *testing.T) {
	c, err := Card(context.Background(), fake{seats: 12}, "e1")
	if err != nil {
		t.Fatal(err)
	}
	if c.Price != "39,50 €" || c.Badge != "Plus que 12 places" || len(c.Similar) != 2 {
		t.Fatalf("%+v", c)
	}
	b, _ := json.Marshal(c)
	if len(b) > 300 {
		t.Fatalf("réponse trop lourde pour le mobile : %d octets", len(b))
	}
}

func TestOptionalFailureDegrades(t *testing.T) {
	c, err := Card(context.Background(), fake{seats: 0, failSimilar: true}, "e1")
	if err != nil || !c.SoldOut || c.Similar == nil || len(c.Similar) != 0 {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestEssentialFailureFails(t *testing.T) {
	if _, err := Card(context.Background(), fake{failEvent: true}, "e1"); err == nil {
		t.Fatal("erreur attendue")
	}
}
