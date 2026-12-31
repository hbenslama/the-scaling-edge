// Package acl implements the P005 Bounded Context pattern from the book
// The Scaling Edge: Scena's ticketing does not reuse the catalog model, it
// translates it at its boundary.
// Tested companion code: go test -race ./...
package acl

import (
	"errors"
	"fmt"
	"time"
)

// CatalogEvent: an "event" as the catalog sees it (what gets published).
type CatalogEvent struct {
	ID       string
	Title    string
	Artists  []string
	StartsAt string // RFC 3339, typed by the organizer
	VenueID  string
	Capacity int
}

// Show: a "show" as ticketing means it (what is sold).
type Show struct {
	ShowID    string
	EventRef  string
	Opens     time.Time
	SeatsLeft int
}

var ErrUnsellable = errors.New("acl: event cannot be sold")

// ToShow translates the catalog's model into the ticketing model.
// Ticketing keeps only what it understands and checks its own rules.
func ToShow(e CatalogEvent) (Show, error) {
	t, err := time.Parse(time.RFC3339, e.StartsAt) // ① external format
	if err != nil {
		return Show{}, fmt.Errorf("%w: date %q", ErrUnsellable, e.StartsAt)
	}
	if e.Capacity <= 0 { // ② a ticketing rule
		return Show{}, fmt.Errorf("%w: seats %d", ErrUnsellable, e.Capacity)
	}
	return Show{
		ShowID:    "show-" + e.ID, // ③ identity owned by the context
		EventRef:  e.ID,           // link to the other context, nothing more
		Opens:     t.UTC(),
		SeatsLeft: e.Capacity,
	}, nil
}
