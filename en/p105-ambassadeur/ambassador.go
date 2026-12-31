// Package ambassador implements the P105 Ambassador pattern from the book
// The Scaling Edge: a local proxy carries the connection to the remote
// service (endpoints, timeouts, retries), and the business code simply
// calls localhost.
// Tested companion code: go test -race ./...
package ambassador

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

// Ambassador talks to the remote service on behalf of the application.
type Ambassador struct {
	Endpoints []string      // replicas of the remote service
	Tries     int           // attempts in total
	PerTry    time.Duration // timeout of each attempt
	Client    *http.Client
	Log       func(string)
	next      atomic.Int64
}

// Get sends an idempotent request, switching replicas on each
// failure.
func (a *Ambassador) Get(ctx context.Context, path string) (int, error) {
	var last error
	for try := 1; try <= a.Tries; try++ {
		n := a.next.Add(1) - 1
		base := a.Endpoints[int(n)%len(a.Endpoints)]       // ① round robin
		tctx, cancel := context.WithTimeout(ctx, a.PerTry) // ②
		req, _ := http.NewRequestWithContext(tctx, "GET", base+path, nil)
		resp, err := a.Client.Do(req)
		cancel()
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 500 { // ③ 4xx: no point retrying
				return resp.StatusCode, nil
			}
			err = fmt.Errorf("status %d", resp.StatusCode)
		}
		a.Log(fmt.Sprintf("attempt %d: %v", try, err))
		last = err
		backoff := time.Duration(try*try) * 10 * time.Millisecond
		select { // ④ growing wait
		case <-time.After(backoff):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	return 0, fmt.Errorf("giving up after %d attempts: %w", a.Tries, last)
}
