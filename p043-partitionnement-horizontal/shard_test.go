package shard

import (
	"fmt"
	"testing"
)

func hosts(prefix string, n int) []string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf("%s%02d", prefix, i))
	}
	return out
}

func TestLayout(t *testing.T) {
	m := New(480, hosts("db", 32))
	per := map[string]int{}
	for _, h := range m.place {
		per[h]++
	}
	if len(per) != 32 || per["db00"] != 15 || per["db31"] != 15 {
		t.Fatal(per)
	}
}

func TestRebalanceKeepsShards(t *testing.T) {
	m := New(480, hosts("db", 32))
	keys := map[string]int{}
	for i := range 10000 {
		k := fmt.Sprint("org-", i)
		keys[k] = m.ShardOf(k)
	}
	moves := m.Rebalance(hosts("new", 8))
	per := map[string]int{}
	for _, h := range m.place {
		per[h]++
	}
	if len(per) != 40 {
		t.Fatal(len(per))
	}
	for h, n := range per {
		if n != 12 {
			t.Fatalf("%s : %d partitions", h, n)
		}
	}
	if len(moves) != 96 {
		t.Fatalf("%d déplacements", len(moves))
	}
	for k, s := range keys {
		if m.ShardOf(k) != s {
			t.Fatal("une clé a changé de partition")
		}
	}
}
