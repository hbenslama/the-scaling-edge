package metering

import (
	"math"
	"testing"
)

// Corrigé de l'exercice de la fiche P100. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Shares répartit plusieurs factures, chacune selon sa propre mesure.
func (m *Meter) Shares(bills map[string]float64) map[string]float64 {
	out := map[string]float64{}
	for metric, cost := range bills {
		for _, l := range m.Margins(metric, cost, nil) {
			out[l.Tenant] += l.Cost
		}
	}
	return out
}

func TestStorageChangesTheRanking(t *testing.T) {
	m := &Meter{}
	m.Record("festival", "cpu-s", 900)
	m.Record("festival", "gb-month", 10)
	m.Record("archive", "cpu-s", 100)
	m.Record("archive", "gb-month", 990)
	got := m.Shares(map[string]float64{"cpu-s": 1000, "gb-month": 2000})
	if math.Abs(got["festival"]-920) > 0.01 || math.Abs(got["archive"]-2080) > 0.01 {
		t.Fatalf("%v", got) // au calcul seul : 900 et 100
	}
}
