// Package acl implements the P008 Anti-Corruption Layer pattern from the
// book The Scaling Edge: Scena reads the tickets of Billetel, an acquired
// system, without letting its old model into its own.
// Tested companion code: go test -race ./...
package acl

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// LegacyTicket: the format returned by the Billetel API, as is.
type LegacyTicket struct {
	TktNum   string // "BT-000123"
	Stat     string // "A" active, "R" refunded, "X" canceled, "U" used
	PriceTxt string // amount including tax in cents, as text
	ShowDt   string // "12/03/2027 20:30", Paris time
}

// LegacyClient: what the layer expects from the old system.
type LegacyClient interface {
	Ticket(ctx context.Context, num string) (LegacyTicket, error)
}

// Status and Ticket: Scena's model, the only one its code sees.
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

var ErrLegacyData = errors.New("acl: invalid Billetel data")

var statuses = map[string]Status{
	"A": Valid, "R": Refunded, "X": Cancelled, "U": Scanned,
}

var paris, _ = time.LoadLocation("Europe/Paris")

// Adapter translates at the boundary; the rest of Scena ignores Billetel.
type Adapter struct{ Client LegacyClient }

func (a Adapter) Ticket(ctx context.Context, id string) (Ticket, error) {
	lt, err := a.Client.Ticket(ctx, id)
	if err != nil {
		return Ticket{}, fmt.Errorf("acl: billetel: %w", err)
	}
	st, ok := statuses[lt.Stat] // ① status codes translated
	if !ok {
		return Ticket{}, fmt.Errorf("%w: status %q", ErrLegacyData, lt.Stat)
	}
	cts, err := strconv.ParseInt(lt.PriceTxt, 10, 64) // ② text to integer
	if err != nil || cts < 0 {
		return Ticket{}, fmt.Errorf("%w: price %q", ErrLegacyData,
			lt.PriceTxt)
	}
	at, err := time.ParseInLocation("02/01/2006 15:04", lt.ShowDt, paris)
	if err != nil {
		return Ticket{}, fmt.Errorf("%w: date %q", ErrLegacyData,
			lt.ShowDt)
	}
	return Ticket{ID: lt.TktNum, Status: st, PriceCts: cts,
		StartsAt: at.UTC()}, nil // ③ local time to UTC
}
