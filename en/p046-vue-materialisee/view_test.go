package mview

import "testing"

func TestIncrementalEqualsRebuild(t *testing.T) {
	sales := []Sale{
		{"s1", "nord", 2, 7900}, {"s2", "nord", 4, 15800}, {"s3", "opera", 1, 9000},
	}
	v := New()
	for _, s := range sales {
		v.Apply(s)
	}
	v.Apply(sales[0]) // duplicate
	r := Rebuild(sales)
	if v.Get("nord") != r.Get("nord") || v.Get("nord").Tickets != 6 {
		t.Fatal(v.Get("nord"), r.Get("nord"))
	}
}
