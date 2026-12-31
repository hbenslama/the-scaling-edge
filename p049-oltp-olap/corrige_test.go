package olap

import (
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P049. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Monthly : les colonnes de la fiche, plus le mois calculé au chargement.
type Monthly struct {
	Columns
	Month []string
}

func LoadMonthly(rows []Order, paidAt []time.Time, loc *time.Location) Monthly {
	m := Monthly{Columns: Load(rows)}
	for _, at := range paidAt {
		m.Month = append(m.Month, at.In(loc).Format("2006-01")) // fuseau du rapport, fixé une fois
	}
	return m
}

func (m Monthly) RevenueByMonth() map[string]int64 {
	out := map[string]int64{}
	for i, month := range m.Month { // trois colonnes lues : mois, montant, statut
		if m.Status[i] == "paid" {
			out[month] += m.AmountCts[i]
		}
	}
	return out
}

func TestRevenueByMonth(t *testing.T) {
	paris := time.FixedZone("Paris", 3600)
	rows := []Order{{AmountCts: 100, Status: "paid"}, {AmountCts: 50, Status: "refunded"}, {AmountCts: 30, Status: "paid"}}
	at := []time.Time{
		time.Date(2027, 1, 31, 22, 30, 0, 0, time.UTC),
		time.Date(2027, 1, 31, 22, 40, 0, 0, time.UTC),
		time.Date(2027, 1, 31, 23, 30, 0, 0, time.UTC), // déjà février à Paris
	}
	got := LoadMonthly(rows, at, paris).RevenueByMonth()
	if got["2027-01"] != 100 || got["2027-02"] != 30 {
		t.Fatalf("%v", got)
	}
}
