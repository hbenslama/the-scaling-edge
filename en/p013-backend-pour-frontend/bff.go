// Package bff implements the P013 Backends for Frontends pattern from the
// book The Scaling Edge: Scena's mobile BFF builds the "concert page"
// screen in a single call, in the exact format the app needs.
// Tested companion code: go test -race ./...
package bff

import (
	"context"
	"fmt"
	"sync"
)

// The internal, generic services know nothing about screens.
type Services interface {
	Event(ctx context.Context, id string) (Event, error)
	SeatsLeft(ctx context.Context, id string) (int, error)
	Similar(ctx context.Context, id string) ([]string, error)
}

type Event struct {
	ID, Title, Venue string
	PriceCts         int64
	Description      string // long text, useless on mobile
}

// MobileCard: exactly what the screen shows, nothing more.
type MobileCard struct {
	Title    string   `json:"title"`
	Subtitle string   `json:"subtitle"`
	Price    string   `json:"price"`
	Badge    string   `json:"badge,omitempty"`
	Similar  []string `json:"similar"`
	SoldOut  bool     `json:"soldOut"`
}

func Card(ctx context.Context, s Services, id string) (MobileCard, error) {
	var (
		ev       Event
		seats    int
		similar  []string
		evErr    error
		seatsErr error
		wg       sync.WaitGroup
	)
	wg.Add(3) // ① three calls in parallel
	go func() { defer wg.Done(); ev, evErr = s.Event(ctx, id) }()
	go func() { defer wg.Done(); seats, seatsErr = s.SeatsLeft(ctx, id) }()
	go func() { defer wg.Done(); similar, _ = s.Similar(ctx, id) }()
	wg.Wait()
	if evErr != nil || seatsErr != nil { // ② the essentials must answer
		return MobileCard{}, fmt.Errorf("bff: card %s unavailable", id)
	}
	c := MobileCard{
		Title:    ev.Title,
		Subtitle: ev.Venue,
		Price:    euros(ev.PriceCts), // ③ formatted for the screen
		Similar:  similar,            // ④ optional: empty on failure
		SoldOut:  seats == 0,
	}
	if seats > 0 && seats < 50 {
		c.Badge = fmt.Sprintf("Only %d seats left", seats)
	}
	if c.Similar == nil {
		c.Similar = []string{}
	}
	return c, nil
}

func euros(cts int64) string {
	return fmt.Sprintf("€%d.%02d", cts/100, cts%100)
}
