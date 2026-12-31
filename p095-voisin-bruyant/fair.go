// Package noisy implémente le pattern P095 Maîtrise du voisin bruyant du
// livre The Scaling Edge : une file par client, servies à tour de rôle,
// pour qu'un client qui lance mille exports n'en fasse pas attendre un
// autre qui en lance trois.
// Code compagnon testé : go test -race ./...
package noisy

type FairQueue struct {
	queues map[string][]string
	order  []string // clients ayant du travail, dans l'ordre de passage
	next   int
}

func (q *FairQueue) Push(tenant, job string) {
	if q.queues == nil {
		q.queues = map[string][]string{}
	}
	if len(q.queues[tenant]) == 0 {
		q.order = append(q.order, tenant) // ① le client entre dans la ronde
	}
	q.queues[tenant] = append(q.queues[tenant], job)
}

// Next sert un travail du client suivant, quelle que soit sa file.
func (q *FairQueue) Next() (tenant, job string, ok bool) {
	if len(q.order) == 0 {
		return "", "", false
	}
	q.next %= len(q.order)
	tenant = q.order[q.next] // ② un tour par client, pas par travail
	job = q.queues[tenant][0]
	q.queues[tenant] = q.queues[tenant][1:]
	if len(q.queues[tenant]) == 0 { // ③ file vide : il quitte la ronde
		q.order = append(q.order[:q.next], q.order[q.next+1:]...)
	} else {
		q.next++
	}
	return tenant, job, true
}
