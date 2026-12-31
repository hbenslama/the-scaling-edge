// Package acl implémente le pattern P005 Contexte délimité du livre
// The Scaling Edge : la billetterie de Scena ne réutilise pas le modèle
// du catalogue, elle le traduit à sa frontière.
// Code compagnon testé : go test -race ./...
package acl

import (
	"errors"
	"fmt"
	"time"
)

// CatalogEvent : un « événement » au sens du catalogue (ce qu'on publie).
type CatalogEvent struct {
	ID       string
	Title    string
	Artists  []string
	StartsAt string // RFC 3339, saisi par l'organisateur
	VenueID  string
	Capacity int
}

// Show : une « séance » au sens de la billetterie (ce qu'on vend).
type Show struct {
	ShowID    string
	EventRef  string
	Opens     time.Time
	SeatsLeft int
}

var ErrUnsellable = errors.New("acl: événement non vendable")

// ToShow traduit le modèle du catalogue vers celui de la billetterie.
// La billetterie ne garde que ce qu'elle comprend et vérifie ses règles.
func ToShow(e CatalogEvent) (Show, error) {
	t, err := time.Parse(time.RFC3339, e.StartsAt) // ① format externe
	if err != nil {
		return Show{}, fmt.Errorf("%w: date %q", ErrUnsellable, e.StartsAt)
	}
	if e.Capacity <= 0 { // ② règle propre à la billetterie
		return Show{}, fmt.Errorf("%w: jauge %d", ErrUnsellable, e.Capacity)
	}
	return Show{
		ShowID:    "show-" + e.ID, // ③ identité propre au contexte
		EventRef:  e.ID,           // lien vers l'autre contexte, rien de plus
		Opens:     t.UTC(),
		SeatsLeft: e.Capacity,
	}, nil
}
