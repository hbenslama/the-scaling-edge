package breaker_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	breaker "github.com/hbenslama/the-scaling-edge/p063-disjoncteur"
)

// PaymentClient appelle le prestataire de paiement de Scena.
type PaymentClient struct {
	cb      *breaker.Breaker
	charge  func(ctx context.Context, orderID string) error
	enqueue func(orderID string) // repli : file des paiements différés
}

var ErrCardDeclined = errors.New("carte refusée")

func NewPaymentClient(charge func(context.Context, string) error, enqueue func(string)) *PaymentClient {
	cb := breaker.New(breaker.Config{
		FailureThreshold: 5,
		OpenTimeout:      30 * time.Second,
		HalfOpenProbes:   3,
		IsFailure: func(err error) bool { // un refus de carte n'est pas une panne
			return breaker.DefaultIsFailure(err) && !errors.Is(err, ErrCardDeclined)
		},
		OnStateChange: func(from, to breaker.State) {
			fmt.Printf("disjoncteur paiement : %v > %v\n", from, to)
		},
	})
	return &PaymentClient{cb: cb, charge: charge, enqueue: enqueue}
}

// Pay débite la commande, ou la met en attente si le prestataire est coupé.
func (p *PaymentClient) Pay(ctx context.Context, id string) (string, error) {
	err := p.cb.Do(func() error {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second) // P061 Timeout
		defer cancel()
		return p.charge(ctx, id)
	})
	switch {
	case err == nil:
		return "payée", nil
	case errors.Is(err, ErrCardDeclined):
		return "", err // erreur métier : remontée telle quelle
	default:
		p.enqueue(id) // P065 Repli : billets réservés, paiement différé
		return "en attente de paiement", nil
	}
}

func Example() {
	down := func(ctx context.Context, id string) error { return errors.New("HTTP 503") }
	queued := 0
	client := NewPaymentClient(down, func(string) { queued++ })

	for i := 0; i < 7; i++ {
		_, _ = client.Pay(context.Background(), fmt.Sprintf("CMD-%d", i))
	}
	fmt.Println("commandes en attente :", queued)
	// Output:
	// disjoncteur paiement : fermé > ouvert
	// commandes en attente : 7
}
