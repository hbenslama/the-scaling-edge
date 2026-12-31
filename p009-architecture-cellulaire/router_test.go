package cell

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestStickyAndBalanced(t *testing.T) {
	r := NewRouter(Cell{"c1", 2, true}, Cell{"c2", 2, true})
	a, _ := r.Route("org-a")
	b, _ := r.Route("org-b")
	if a == b {
		t.Fatalf("pas d'équilibrage : %s %s", a, b)
	}
	if again, _ := r.Route("org-a"); again != a {
		t.Fatal("placement instable")
	}
}

func TestCapacityIsBounded(t *testing.T) {
	r := NewRouter(Cell{"c1", 1, true})
	r.Route("org-a")
	if _, err := r.Route("org-b"); !errors.Is(err, ErrNoCapacity) {
		t.Fatalf("err = %v", err)
	}
}

func TestSickCellKeepsItsTenantsButGetsNoNewOnes(t *testing.T) {
	r := NewRouter(Cell{"c1", 5, true}, Cell{"c2", 5, true})
	a, _ := r.Route("org-a")
	r.SetHealthy(a, false)
	if got, _ := r.Route("org-a"); got != a {
		t.Fatal("un organisateur ne doit pas fuir vers une autre cellule")
	}
	if got, _ := r.Route("org-new"); got == a {
		t.Fatal("nouveau venu placé dans une cellule malade")
	}
}

func TestMove(t *testing.T) {
	r := NewRouter(Cell{"c1", 1, true}, Cell{"c2", 1, true})
	a, _ := r.Route("org-a")
	other := map[string]string{"c1": "c2", "c2": "c1"}[a]
	if err := r.Move("org-a", other); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.Route("org-a"); got != other {
		t.Fatal(got)
	}
	if err := r.Move("org-x", "c1"); err == nil {
		t.Fatal("organisateur inconnu déplacé")
	}
}

func TestConcurrentRouting(t *testing.T) {
	r := NewRouter(Cell{"c1", 50, true}, Cell{"c2", 50, true})
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() { defer wg.Done(); r.Route(fmt.Sprint("org-", i)) }()
	}
	wg.Wait()
	if r.load["c1"] != 50 || r.load["c2"] != 50 {
		t.Fatalf("charge = %v", r.load)
	}
}
