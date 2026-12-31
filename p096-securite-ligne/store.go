package rls

import (
	"context"
	"sync"
)

type Order struct {
	Tenant, ID string
	Amount     int
}

// Store joue le rôle de la base avec une politique RLS active.
type Store struct {
	mu   sync.Mutex
	rows []Order
}

// List ne prend pas de client en paramètre : l'oublier est impossible.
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

// Insert vérifie que la ligne appartient au client du contexte.
func (s *Store) Insert(ctx context.Context, o Order) error {
	t, err := TenantFrom(ctx)
	if err != nil {
		return err
	}
	if o.Tenant == "" {
		o.Tenant = t // ③ rempli par la couche de données, pas par l'appelant
	}
	if o.Tenant != t {
		return ErrCross // ④ WITH CHECK : écrire chez un autre est refusé
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows = append(s.rows, o)
	return nil
}
