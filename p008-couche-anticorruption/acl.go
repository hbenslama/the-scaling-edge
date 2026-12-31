// Package acl implémente le pattern P008 Couche anticorruption du livre
// The Scaling Edge : Scena lit les billets de Billetel, système racheté,
// sans laisser son vieux modèle entrer dans le sien.
// Code compagnon testé : go test -race ./...
package acl

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// LegacyTicket : le format renvoyé par l'API de Billetel, tel quel.
type LegacyTicket struct {
	NumBillet string // "BT-000123"
	Etat      string // "A" actif, "R" remboursé, "X" annulé, "U" utilisé
	PrixCts   string // montant TTC en centimes, sous forme de texte
	DateSeanc string // "12/03/2027 20:30", heure de Paris
}

// LegacyClient : ce que la couche attend de l'ancien système.
type LegacyClient interface {
	Ticket(ctx context.Context, num string) (LegacyTicket, error)
}

// Status et Ticket : le modèle de Scena, le seul que voit son code.
type Status int

const (
	Valid Status = iota + 1
	Refunded
	Cancelled
	Scanned
)

type Ticket struct {
	ID       string
	Status   Status
	PriceCts int64
	StartsAt time.Time
}

var ErrLegacyData = errors.New("acl: donnée Billetel invalide")

var statuses = map[string]Status{
	"A": Valid, "R": Refunded, "X": Cancelled, "U": Scanned,
}

var paris, _ = time.LoadLocation("Europe/Paris")

// Adapter traduit à la frontière ; le reste de Scena ignore Billetel.
type Adapter struct{ Client LegacyClient }

func (a Adapter) Ticket(ctx context.Context, id string) (Ticket, error) {
	lt, err := a.Client.Ticket(ctx, id)
	if err != nil {
		return Ticket{}, fmt.Errorf("acl: billetel: %w", err)
	}
	st, ok := statuses[lt.Etat] // ① codes d'état traduits
	if !ok {
		return Ticket{}, fmt.Errorf("%w: état %q", ErrLegacyData, lt.Etat)
	}
	cts, err := strconv.ParseInt(lt.PrixCts, 10, 64) // ② texte en entier
	if err != nil || cts < 0 {
		return Ticket{}, fmt.Errorf("%w: prix %q", ErrLegacyData, lt.PrixCts)
	}
	at, err := time.ParseInLocation("02/01/2006 15:04", lt.DateSeanc, paris)
	if err != nil {
		return Ticket{}, fmt.Errorf("%w: date %q", ErrLegacyData,
			lt.DateSeanc)
	}
	return Ticket{ID: lt.NumBillet, Status: st, PriceCts: cts,
		StartsAt: at.UTC()}, nil // ③ heure locale vers UTC
}
