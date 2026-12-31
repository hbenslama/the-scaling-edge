// Package notify implements the P031 Event Notification pattern from the
// book The Scaling Edge: the event only says "this order has changed"; the
// subscriber goes and reads the current state if it needs it.
// Tested companion code: go test -race ./...
package notify

import "context"

// Notification: a fact and an ID, no business data.
type Notification struct {
	ID       string // event ID, for duplicates
	Type     string // "order.updated"
	Resource string // "orders/ord-81"
}

type Order struct {
	ID      string
	Status  string
	Version int
}

// Fetch reads the current state from the producer (API, P012).
type Fetch func(ctx context.Context, resource string) (Order, error)

// Handler reacts by reading the latest state. Local memory here:
// in production, the record from P030.
func Handler(fetch Fetch, act func(Order)) func(context.Context,
	Notification) error {
	seen := map[string]bool{}
	return func(ctx context.Context, n Notification) error {
		if seen[n.ID] { // ① duplicate: already done (P030)
			return nil
		}
		o, err := fetch(ctx, n.Resource) // ② state comes from the producer
		if err != nil {
			return err // ③ the queue will redeliver it
		}
		act(o) // ④ always on the latest version
		seen[n.ID] = true
		return nil
	}
}
