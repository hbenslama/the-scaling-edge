// Package shard implements the P043 Sharding pattern from the book The
// Scaling Edge: many logical partitions, spread over a few physical
// databases, so that databases can be added without rehashing.
// Tested companion code: go test -race ./...
package shard

import (
	"hash/fnv"
	"sort"
)

// Map: Logical partitions, each placed on a host.
type Map struct {
	Logical int
	place   []string // logical partition -> physical host
}

// New spreads the logical partitions in equal blocks over the hosts.
func New(logical int, hosts []string) *Map {
	m := &Map{Logical: logical, place: make([]string, logical)}
	per := logical / len(hosts)
	for i := range m.place {
		m.place[i] = hosts[min(i/per, len(hosts)-1)]
	}
	return m
}

// ShardOf: the partition key (here the organizer) decides everything.
func (m *Map) ShardOf(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() % uint32(m.Logical)) // ① fixed forever
}

// HostOf: the only information that changes during a rebalance.
func (m *Map) HostOf(key string) string { return m.place[m.ShardOf(key)] }

// Move: a whole logical partition changes host.
type Move struct {
	Shard    int
	From, To string
}

// Rebalance adds hosts by giving them whole partitions taken from the
// busiest hosts; no key changes partition.
func (m *Map) Rebalance(newHosts []string) []Move {
	count := map[string][]int{}
	for s, h := range m.place {
		count[h] = append(count[h], s)
	}
	total := len(count) + len(newHosts)
	target := m.Logical / total // ② target partitions per host
	var moves []Move
	for _, nh := range newHosts {
		for len(count[nh]) < target {
			from := busiest(count)
			s := count[from][len(count[from])-1]
			count[from] = count[from][:len(count[from])-1]
			count[nh] = append(count[nh], s)
			m.place[s] = nh // ③ move a partition, not keys
			moves = append(moves, Move{s, from, nh})
		}
	}
	return moves
}

func busiest(count map[string][]int) string {
	hosts := make([]string, 0, len(count))
	for h := range count {
		hosts = append(hosts, h)
	}
	sort.Slice(hosts, func(i, j int) bool {
		if len(count[hosts[i]]) != len(count[hosts[j]]) {
			return len(count[hosts[i]]) > len(count[hosts[j]])
		}
		return hosts[i] < hosts[j]
	})
	return hosts[0]
}
