package breaker_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	breaker "github.com/hbenslama/the-scaling-edge/en/p063-disjoncteur"
)

// PaymentClient calls Scena's payment provider.
type PaymentClient struct {
	cb      *breaker.Breaker
	charge  func(ctx context.Context, orderID string) error
	enqueue func(orderID string) // fallback: queue of deferred payments
}

var ErrCardDeclined = errors.New("card declined")

func NewPaymentClient(charge func(context.Context, string) error, enqueue func(string)) *PaymentClient {
	cb := breaker.New(breaker.Config{
		FailureThreshold: 5,
		OpenTimeout:      30 * time.Second,
		HalfOpenProbes:   3,
		IsFailure: func(err error) bool { // a declined card is not an outage
			return breaker.DefaultIsFailure(err) && !errors.Is(err, ErrCardDeclined)
		},
		OnStateChange: func(from, to breaker.State) {
			fmt.Printf("payment breaker: %v > %v\n", from, to)
		},
	})
	return &PaymentClient{cb: cb, charge: charge, enqueue: enqueue}
}

// Pay charges the order, or queues it if the provider is cut off.
func (p *PaymentClient) Pay(ctx context.Context, id string) (string, error) {
	err := p.cb.Do(func() error {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second) // P061 Timeout
		defer cancel()
		return p.charge(ctx, id)
	})
	switch {
	case err == nil:
		return "paid", nil
	case errors.Is(err, ErrCardDeclined):
		return "", err // business error: returned as is
	default:
		p.enqueue(id) // P065 Fallback: tickets held, payment deferred
		return "awaiting payment", nil
	}
}

func Example() {
	down := func(ctx context.Context, id string) error { return errors.New("HTTP 503") }
	queued := 0
	client := NewPaymentClient(down, func(string) { queued++ })

	for i := 0; i < 7; i++ {
		_, _ = client.Pay(context.Background(), fmt.Sprintf("ORD-%d", i))
	}
	fmt.Println("orders waiting:", queued)
	// Output:
	// payment breaker: closed > open
	// orders waiting: 7
}
