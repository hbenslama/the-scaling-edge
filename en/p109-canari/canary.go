// Package canary implements the P109 Canary Release pattern from the book
// The Scaling Edge: the new version receives a growing share of the
// traffic, and each step is judged against the version in service.
// Tested companion code: go test -race ./...
package canary

import (
	"fmt"
	"hash/fnv"
)

// InCanary always puts the same user on the same side.
func InCanary(user string, percent uint32) bool {
	h := fnv.New32a()
	h.Write([]byte(user))
	return h.Sum32()%100 < percent // ① stable from one request to the next
}

// Stats: measurements of a version over the duration of the step.
type Stats struct {
	Requests, Errors int
	P99ms            float64
}

func (s Stats) errRate() float64 {
	return float64(s.Errors) / float64(s.Requests)
}

// Judge compares the canary with the version in service, measured at the
// same time: same traffic, same hour.
func Judge(base, can Stats, maxErrDelta, maxLatRatio float64) error {
	if can.Requests < 500 { // ② too few requests to conclude
		return fmt.Errorf("sample too small: %d", can.Requests)
	}
	if d := can.errRate() - base.errRate(); d > maxErrDelta { // ③
		return fmt.Errorf("errors %.1f%% vs %.1f%%",
			100*can.errRate(), 100*base.errRate())
	}
	if can.P99ms > base.P99ms*maxLatRatio { // ④
		return fmt.Errorf("p99 %.0f ms vs %.0f ms",
			can.P99ms, base.P99ms)
	}
	return nil
}
