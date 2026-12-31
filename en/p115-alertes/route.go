// Package alerts implements the P115 Symptom-Based Alerting pattern from
// the book The Scaling Edge: on-call is only paged for what the customer
// suffers; causes go to tickets and dashboards.
// Tested companion code: go test -race ./...
package alerts

import (
	"fmt"
	"sort"
)

// Alert: an alert raised by monitoring.
type Alert struct {
	Name, Service string
	Symptom       bool // does the customer suffer from it?
}

// Route decides who gets disturbed, and how.
func Route(alerts []Alert) (pages []string, tickets int) {
	bySvc := map[string][]string{}
	for _, a := range alerts {
		if !a.Symptom { // ① a cause alone pages no one
			tickets++
			continue
		}
		bySvc[a.Service] = append(bySvc[a.Service], a.Name)
	}
	svcs := make([]string, 0, len(bySvc))
	for s := range bySvc {
		svcs = append(svcs, s)
	}
	sort.Strings(svcs)
	for _, s := range svcs { // ② one page per journey, not per alert
		pages = append(pages, fmt.Sprintf("page: %s (%d signals)",
			s, len(bySvc[s])))
	}
	return pages, tickets
}
