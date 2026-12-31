// Package shard implémente le pattern P043 Partitionnement horizontal du
// livre The Scaling Edge : beaucoup de partitions logiques, réparties sur
// peu de bases physiques, pour pouvoir ajouter des bases sans rehacher.
// Code compagnon testé : go test -race ./...
package shard

import (
	"hash/fnv"
	"sort"
)

// Map : Logical partitions logiques, chacune placée sur un hôte.
type Map struct {
	Logical int
	place   []string // partition logique -> hôte physique
}

// New répartit les partitions logiques en blocs égaux sur les hôtes.
func New(logical int, hosts []string) *Map {
	m := &Map{Logical: logical, place: make([]string, logical)}
	per := logical / len(hosts)
	for i := range m.place {
		m.place[i] = hosts[min(i/per, len(hosts)-1)]
	}
	return m
}

// ShardOf : la clé de partition (ici l'organisateur) décide de tout.
func (m *Map) ShardOf(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() % uint32(m.Logical)) // ① fixe pour toujours
}

// HostOf : la seule information qui change lors d'un rééquilibrage.
func (m *Map) HostOf(key string) string { return m.place[m.ShardOf(key)] }

// Move : une partition logique entière change d'hôte.
type Move struct {
	Shard    int
	From, To string
}

// Rebalance ajoute des hôtes en leur donnant des partitions entières,
// prises aux hôtes les plus chargés ; aucune clé ne change de partition.
func (m *Map) Rebalance(newHosts []string) []Move {
	count := map[string][]int{}
	for s, h := range m.place {
		count[h] = append(count[h], s)
	}
	total := len(count) + len(newHosts)
	target := m.Logical / total // ② partitions visées par hôte
	var moves []Move
	for _, nh := range newHosts {
		for len(count[nh]) < target {
			from := busiest(count)
			s := count[from][len(count[from])-1]
			count[from] = count[from][:len(count[from])-1]
			count[nh] = append(count[nh], s)
			m.place[s] = nh // ③ on déplace une partition, pas des clés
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
