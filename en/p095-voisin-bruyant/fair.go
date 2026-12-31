// Package noisy implements the P095 Noisy Neighbor Mitigation pattern from
// the book The Scaling Edge: one queue per customer, served in turn, so
// that a customer launching a thousand exports does not make another one
// launching three wait.
// Tested companion code: go test -race ./...
package noisy

type FairQueue struct {
	queues map[string][]string
	order  []string // customers with work to do, in order of service
	next   int
}

func (q *FairQueue) Push(tenant, job string) {
	if q.queues == nil {
		q.queues = map[string][]string{}
	}
	if len(q.queues[tenant]) == 0 {
		q.order = append(q.order, tenant) // ① the client joins the round
	}
	q.queues[tenant] = append(q.queues[tenant], job)
}

// Next serves a job from the next client, whatever its queue length.
func (q *FairQueue) Next() (tenant, job string, ok bool) {
	if len(q.order) == 0 {
		return "", "", false
	}
	q.next %= len(q.order)
	tenant = q.order[q.next] // ② one turn per client, not per job
	job = q.queues[tenant][0]
	q.queues[tenant] = q.queues[tenant][1:]
	if len(q.queues[tenant]) == 0 { // ③ empty queue: it leaves the round
		q.order = append(q.order[:q.next], q.order[q.next+1:]...)
	} else {
		q.next++
	}
	return tenant, job, true
}
