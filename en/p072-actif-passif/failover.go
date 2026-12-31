// Package activepassive implements the P072 Multi-Region Active-Passive
// pattern from the book The Scaling Edge: one region serves, the other
// waits; the failover is triggered by repeated failures, never by a single
// one.
// Tested companion code: go test -race ./...
package activepassive

type Failover struct {
	Active, Standby string
	Threshold       int  // consecutive failures before failover
	Manual          bool // the failover waits for a human approval
	fails           int
	Pending         bool
}

// Observe receives the result of a probe of the active region.
func (f *Failover) Observe(ok bool) (switched bool) {
	if ok {
		f.fails = 0 // ① a success resets the counter
		return false
	}
	f.fails++
	if f.fails < f.Threshold {
		return false
	}
	if f.Manual {
		f.Pending = true // ② alert on-call, do not fail over alone
		return false
	}
	return f.Promote()
}

// Promote fails over: the standby region becomes active.
func (f *Failover) Promote() bool {
	f.Active, f.Standby = f.Standby, f.Active // ③ DNS, promoted DB, quotas
	f.fails, f.Pending = 0, false
	return true
}
