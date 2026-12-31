package rls

import (
	"context"
	"sync"
	"testing"
)

func TestConcurrentTenantsNeverMix(t *testing.T) {
	var s Store
	var wg sync.WaitGroup
	for _, tenant := range []string{"a", "b", "c"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := WithTenant(context.Background(), tenant)
			for range 100 {
				s.Insert(ctx, Order{ID: "x"})
			}
		}()
	}
	wg.Wait()
	for _, tenant := range []string{"a", "b", "c"} {
		rows, _ := s.List(WithTenant(context.Background(), tenant))
		for _, r := range rows {
			if r.Tenant != tenant {
				t.Fatalf("%s voit une ligne de %s", tenant, r.Tenant)
			}
		}
		if len(rows) != 100 {
			t.Fatalf("%s : %d lignes", tenant, len(rows))
		}
	}
}
