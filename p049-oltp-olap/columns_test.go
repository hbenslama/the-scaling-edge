package olap

import "testing"

func TestUnpaidIgnored(t *testing.T) {
	c := Load([]Order{
		{City: "Lyon", AmountCts: 100, Status: "paid"},
		{City: "Lyon", AmountCts: 900, Status: "refunded"},
	})
	rev, _ := c.RevenueByCity()
	if rev["Lyon"] != 100 {
		t.Fatalf("obtenu %d", rev["Lyon"])
	}
}
