// Package metering implements the P100 Per-Tenant Metering pattern from
// the book The Scaling Edge: each usage is counted per customer, and the
// shared cost is split pro rata, to know the margin of each customer.
// Tested companion code: go test -race ./...
package metering

import (
	"sort"
	"sync"
)

type Meter struct {
	mu    sync.Mutex
	usage map[string]map[string]float64 // customer -> metric -> quantity
}

// Record is called on each use, with the client from the context (P096).
func (m *Meter) Record(tenant, metric string, qty float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.usage == nil {
		m.usage = map[string]map[string]float64{}
	}
	if m.usage[tenant] == nil {
		m.usage[tenant] = map[string]float64{}
	}
	m.usage[tenant][metric] += qty // ① counted when the use happens
}

type Line struct {
	Tenant        string
	Cost, Revenue float64
}

// Margins allocates the month's infrastructure cost by one metric.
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
		share := u[metric] / total // ② share of the shared cost
		out = append(out, Line{t, share * cost, revenue[t]})
	}
	sort.Slice(out, func(i, j int) bool { // ③ least profitable first
		return out[i].Revenue-out[i].Cost < out[j].Revenue-out[j].Cost
	})
	return out
}
