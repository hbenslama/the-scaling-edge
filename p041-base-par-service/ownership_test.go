package ownership

import "testing"

var owner = map[string]string{
	"orders": "orders", "order_lines": "orders",
	"catalog": "catalog", "payments": "payments",
}

func TestCheck(t *testing.T) {
	ok := []string{
		"SELECT * FROM orders o JOIN order_lines l ON l.order_id = o.id",
		"insert into orders (id) values ($1)",
	}
	if v := Check("orders", ok, owner); len(v) != 0 {
		t.Fatal(v)
	}
	bad := []string{"SELECT o.id, p.status FROM orders o JOIN payments p ON p.order_id = o.id"}
	v := Check("orders", bad, owner)
	if len(v) != 1 || v[0].Table != "payments" || v[0].Owner != "payments" {
		t.Fatal(v)
	}
	if v := Check("orders", []string{"UPDATE legacy_stuff SET x = 1"}, owner); len(v) != 1 {
		t.Fatal("table inconnue acceptée")
	}
	if v := Check("orders", []string{"SELECT * FROM payments.charges"}, owner); len(v) != 1 || v[0].Owner != "payments" {
		t.Fatal(v)
	}
	if v := Check("orders", []string{"SELECT * FROM orders.refunds"}, owner); len(v) != 0 {
		t.Fatal(v)
	}
}
