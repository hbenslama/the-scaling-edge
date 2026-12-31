package rls

import (
	"context"
	"sync"
)

type Order struct {
	Tenant, ID string
	Amount     int
}

// Store plays the part of the database with an active RLS policy.
type Store struct {
	mu   sync.Mutex
	rows []Order
}

// List takes no client parameter: forgetting it is impossible.
func (s *Store) List(ctx context.Context) ([]Order, error) {
	t, err := TenantFrom(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Order
	for _, o := range s.rows {
		if o.Tenant == t { // ② USING (tenant_id = current_setting(...))
			out = append(out, o)
		}
	}
	return out, nil
}

// Insert checks that the row belongs to the context's client.
func (s *Store) Insert(ctx context.Context, o Order) error {
	t, err := TenantFrom(ctx)
	if err != nil {
		return err
	}
	if o.Tenant == "" {
		o.Tenant = t // ③ filled in by the data layer, not by the caller
	}
	if o.Tenant != t {
		return ErrCross // ④ WITH CHECK: writing to another is refused
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows = append(s.rows, o)
	return nil
}
