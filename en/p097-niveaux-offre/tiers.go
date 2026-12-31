// Package tiers implements the P097 Service Tiers per Plan pattern from
// the book The Scaling Edge: each plan has its limits, read from a single
// table, and checked before committing the resource.
// Tested companion code: go test -race ./...
package tiers

import "fmt"

type Limits struct {
	RequestsPerMin int
	ParallelExport int
	StorageGB      int
	Priority       int // order of service when saturated
}

var Plans = map[string]Limits{ // ① a single source of truth
	"free": {RequestsPerMin: 60, ParallelExport: 1,
		StorageGB: 1, Priority: 3},
	"pro": {RequestsPerMin: 1200, ParallelExport: 4,
		StorageGB: 50, Priority: 2},
	"enterprise": {RequestsPerMin: 20000, ParallelExport: 20,
		StorageGB: 1000, Priority: 1},
}

type ErrLimit struct {
	Plan, Metric string
	Max          int
}

func (e ErrLimit) Error() string {
	return fmt.Sprintf("limit of plan %s reached: %s = %d",
		e.Plan, e.Metric, e.Max) // ② the message says what, and how to upgrade
}

// CheckExport is called before starting an export.
func CheckExport(plan string, running int) error {
	l, ok := Plans[plan]
	if !ok {
		// ③ unknown plan: the lowest one
		l, plan = Plans["free"], "free"
	}
	if running >= l.ParallelExport {
		return ErrLimit{plan, "concurrent exports", l.ParallelExport}
	}
	return nil
}
