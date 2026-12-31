// Package bff implémente le pattern P013 Backend pour frontend du livre
// The Scaling Edge : le BFF mobile de Scena construit l'écran « fiche
// concert » en un seul appel, au format exact dont l'application a besoin.
// Code compagnon testé : go test -race ./...
package bff

import (
	"context"
	"fmt"
	"sync"
)

// Les services internes, génériques, ignorent tout des écrans.
type Services interface {
	Event(ctx context.Context, id string) (Event, error)
	SeatsLeft(ctx context.Context, id string) (int, error)
	Similar(ctx context.Context, id string) ([]string, error)
}

type Event struct {
	ID, Title, Venue string
	PriceCts         int64
	Description      string // long texte, inutile sur mobile
}

// MobileCard : exactement ce que l'écran affiche, rien de plus.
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
	wg.Add(3) // ① trois appels en parallèle
	go func() { defer wg.Done(); ev, evErr = s.Event(ctx, id) }()
	go func() { defer wg.Done(); seats, seatsErr = s.SeatsLeft(ctx, id) }()
	go func() { defer wg.Done(); similar, _ = s.Similar(ctx, id) }()
	wg.Wait()
	if evErr != nil || seatsErr != nil { // ② l'essentiel doit répondre
		return MobileCard{}, fmt.Errorf("bff: fiche %s indisponible", id)
	}
	c := MobileCard{
		Title:    ev.Title,
		Subtitle: ev.Venue,
		Price:    euros(ev.PriceCts), // ③ formaté pour l'écran
		Similar:  similar,            // ④ facultatif : vide en cas d'échec
		SoldOut:  seats == 0,
	}
	if seats > 0 && seats < 50 {
		c.Badge = fmt.Sprintf("Plus que %d places", seats)
	}
	if c.Similar == nil {
		c.Similar = []string{}
	}
	return c, nil
}

func euros(cts int64) string {
	return fmt.Sprintf("%d,%02d €", cts/100, cts%100)
}
