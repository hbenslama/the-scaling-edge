package outbox

import (
	"errors"
	"testing"
)

func TestAllOrNothing(t *testing.T) {
	db := NewDB()
	err := db.InTx(func(tx *Tx) error {
		tx.SaveOrder("cmd-1", "paid")
		tx.Emit("orders", "order.paid cmd-1")
		return errors.New("contrôle de fraude refusé")
	})
	if err == nil || len(db.orders) != 0 || len(db.outbox) != 0 {
		t.Fatal("écriture partielle")
	}
}

func TestRelayAtLeastOnceInOrder(t *testing.T) {
	db := NewDB()
	for _, id := range []string{"a", "b", "c"} {
		db.InTx(func(tx *Tx) error {
			tx.SaveOrder(id, "paid")
			tx.Emit("orders", id)
			return nil
		})
	}
	var got []string
	calls := 0
	flaky := func(r Row) error {
		calls++
		if calls == 2 {
			return ErrBroker
		}
		got = append(got, r.Payload)
		return nil
	}
	n, err := db.Relay(flaky)
	if n != 1 || !errors.Is(err, ErrBroker) {
		t.Fatal(n, err)
	}
	n, err = db.Relay(flaky)
	if n != 2 || err != nil {
		t.Fatal(n, err)
	}
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Fatal(got)
	}
}

func TestCrashAfterPublishGivesDuplicate(t *testing.T) {
	db := NewDB()
	db.InTx(func(tx *Tx) error { tx.Emit("orders", "x"); return nil })
	seen := 0
	db.Relay(func(Row) error { seen++; return nil })
	db.outbox[0].Published = false // le relais est mort avant de marquer
	db.Relay(func(Row) error { seen++; return nil })
	if seen != 2 {
		t.Fatal("au moins une fois : un doublon est attendu")
	}
}
