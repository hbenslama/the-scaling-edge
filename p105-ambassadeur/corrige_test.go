package ambassadeur

import (
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P105. Énoncé et explication :
// corriges/, à la racine du dépôt.

// gate : un disjoncteur minimal par réplique (P063 donne la version complète).
type gate struct {
	fails int
	until time.Time
}

// Pick saute les répliques ouvertes ; si toutes le sont, il refuse tout de suite.
func Pick(endpoints []string, gates map[string]*gate, start int, now time.Time) (string, bool) {
	for i := range endpoints {
		e := endpoints[(start+i)%len(endpoints)]
		if g := gates[e]; g == nil || !now.Before(g.until) {
			return e, true
		}
	}
	return "", false
}

func Report(gates map[string]*gate, e string, ok bool, now time.Time) {
	g := gates[e]
	if g == nil {
		g = &gate{}
		gates[e] = g
	}
	if ok {
		*g = gate{}
		return
	}
	if g.fails++; g.fails >= 3 {
		g.until = now.Add(10 * time.Second) // un échec après réouverture referme aussitôt
	}
}

func TestSickReplicaIsSkipped(t *testing.T) {
	eps := []string{"r1", "r2", "r3"}
	gates := map[string]*gate{}
	now := time.Unix(0, 0)
	calls := map[string]int{}
	for i := range 90 {
		e, _ := Pick(eps, gates, i, now)
		calls[e]++
		Report(gates, e, e != "r2", now)
	}
	if calls["r2"] != 3 || calls["r1"]+calls["r3"] != 87 {
		t.Fatalf("%v", calls)
	}
	now = now.Add(10 * time.Second)
	if e, _ := Pick(eps, gates, 1, now); e != "r2" {
		t.Fatalf("r2 doit être réessayée: %s", e)
	}
	for _, e := range eps {
		for range 3 {
			Report(gates, e, false, now)
		}
	}
	if _, ok := Pick(eps, gates, 0, now); ok {
		t.Fatal("toutes ouvertes : échec immédiat")
	}
}
