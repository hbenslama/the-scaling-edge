package bff

import (
	"context"
	"errors"
	"testing"
)

// Solution to the exercise of entry P013. Statement and explanation:
// solutions/, at the root of the repository.

// WebPage : the same card, in the website's format: full description and a usable price.
type WebPage struct {
	Title       string   `json:"title"`
	Venue       string   `json:"venue"`
	Description string   `json:"description"` // absent from mobile
	PriceCts    int64    `json:"priceCts"`    // the site formats it per locale
	SeatsLeft   int      `json:"seatsLeft"`
	Similar     []string `json:"similar"`
}

func Page(ctx context.Context, s Services, id string) (WebPage, error) {
	ev, err := s.Event(ctx, id)
	if err != nil {
		return WebPage{}, err
	}
	seats, err := s.SeatsLeft(ctx, id)
	if err != nil {
		return WebPage{}, err
	}
	similar, _ := s.Similar(ctx, id) // optional, as on mobile
	return WebPage{ev.Title, ev.Venue, ev.Description, ev.PriceCts, seats, similar}, nil
}

type stub struct{}

func (stub) Event(context.Context, string) (Event, error) {
	return Event{ID: "e1", Title: "Jazz", Venue: "Olympia", PriceCts: 3950, Description: "4 KB"}, nil
}
func (stub) SeatsLeft(context.Context, string) (int, error)    { return 120, nil }
func (stub) Similar(context.Context, string) ([]string, error) { return nil, errors.New("down") }

func TestSameServicesTwoFormats(t *testing.T) {
	web, err := Page(context.Background(), stub{}, "e1")
	if err != nil || web.Description != "4 KB" || web.PriceCts != 3950 || web.SeatsLeft != 120 {
		t.Fatalf("%+v %v", web, err)
	}
	mobile, err := Card(context.Background(), stub{}, "e1")
	if err != nil || mobile.Title != web.Title {
		t.Fatalf("%+v %v", mobile, err)
	}
}
