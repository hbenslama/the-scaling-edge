package cdc

import (
	"errors"
	"testing"
)

var wal = []Change{
	{1, "orders", "c", "cmd-1", map[string]any{"status": "new"}},
	{2, "sessions", "c", "s1", nil},
	{3, "orders", "u", "cmd-1", map[string]any{"status": "paid"}},
	{4, "orders", "d", "cmd-9", nil},
}

func TestResumeAfterFailure(t *testing.T) {
	c := &Connector{Tables: map[string]bool{"orders": true}}
	var got []int64
	fail := true
	pub := func(ch Change) error {
		if ch.LSN == 3 && fail {
			fail = false
			return errors.New("kafka")
		}
		got = append(got, ch.LSN)
		return nil
	}
	if c.Poll(wal, pub) == nil || c.Offset != 2 {
		t.Fatal(c.Offset)
	}
	if err := c.Poll(wal, pub); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0] != 1 || got[1] != 3 || got[2] != 4 || c.Offset != 4 {
		t.Fatal(got, c.Offset)
	}
}

func TestSnapshotThenStream(t *testing.T) {
	c := &Connector{Tables: map[string]bool{"orders": true}}
	var ops []string
	pub := func(ch Change) error { ops = append(ops, ch.Op); return nil }
	c.Snapshot([]Change{{Table: "orders", Key: "cmd-0"}}, 2, pub)
	c.Poll(wal, pub)
	if len(ops) != 3 || ops[0] != "r" || ops[1] != "u" || ops[2] != "d" {
		t.Fatal(ops)
	}
}
