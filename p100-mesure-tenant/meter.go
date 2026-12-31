// Package metering implémente le pattern P100 Mesure de consommation par
// tenant du livre The Scaling Edge : chaque usage est compté par client,
// et le coût partagé est réparti au prorata, pour connaître la marge de
// chaque client.
// Code compagnon testé : go test -race ./...
package metering

import (
	"sort"
	"sync"
)

type Meter struct {
	mu    sync.Mutex
	usage map[string]map[string]float64 // client -> métrique -> quantité
}

// Record est appelé à chaque usage, avec le client du contexte (P096).
func (m *Meter) Record(tenant, metric string, qty float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.usage == nil {
		m.usage = map[string]map[string]float64{}
	}
	if m.usage[tenant] == nil {
		m.usage[tenant] = map[string]float64{}
	}
	m.usage[tenant][metric] += qty // ① compté au moment de l'usage
}

type Line struct {
	Tenant        string
	Cost, Revenue float64
}

// Margins répartit le coût d'infrastructure du mois selon une métrique.
func (m *Meter) Margins(metric string, cost float64,
	revenue map[string]float64) []Line {
	m.mu.Lock()
	defer m.mu.Unlock()
	total := 0.0
	for _, u := range m.usage {
		total += u[metric]
	}
	var out []Line
	for t, u := range m.usage {
		share := u[metric] / total // ② part du coût partagé
		out = append(out, Line{t, share * cost, revenue[t]})
	}
	sort.Slice(out, func(i, j int) bool { // ③ les moins rentables d'abord
		return out[i].Revenue-out[i].Cost < out[j].Revenue-out[j].Cost
	})
	return out
}
