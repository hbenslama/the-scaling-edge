package olap

import (
	"testing"
	"time"
)

// Solution to the exercise of entry P049. Statement and explanation:
// solutions/, at the root of the repository.

// Monthly : the entry's columns, plus the month computed at load time.
type Monthly struct {
	Columns
	Month []string
}

func LoadMonthly(rows []Order, paidAt []time.Time, loc *time.Location) Monthly {
	m := Monthly{Columns: Load(rows)}
	for _, at := range paidAt {
		m.Month = append(m.Month, at.In(loc).Format("2006-01")) // report time zone, fixed once
	}
	return m
}

func (m Monthly) RevenueByMonth() map[string]int64 {
	out := map[string]int64{}
	for i, month := range m.Month { // three columns read: month, amount, status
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
		time.Date(2027, 1, 31, 23, 30, 0, 0, time.UTC), // already February in Paris
	}
	got := LoadMonthly(rows, at, paris).RevenueByMonth()
	if got["2027-01"] != 100 || got["2027-02"] != 30 {
		t.Fatalf("%v", got)
	}
}
