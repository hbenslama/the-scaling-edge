// Package aggregate implements the P014 Gateway Aggregation pattern from
// the book The Scaling Edge: one client call, several internal calls in
// parallel, a single response, partial if an optional item is missing.
// Tested companion code: go test -race ./...
package aggregate

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Part: an internal call and whether it is required.
type Part struct {
	Fetch    func(ctx context.Context) (any, error)
	Required bool
}

// Result: the data obtained and the list of what is missing.
type Result struct {
	Data    map[string]any `json:"data"`
	Missing []string       `json:"missing,omitempty"`
}

// Aggregate runs every part in parallel under a shared deadline.
func Aggregate(ctx context.Context, budget time.Duration,
	parts map[string]Part) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, budget) // ① one overall budget
	defer cancel()
	type out struct {
		name string
		v    any
		err  error
	}
	ch := make(chan out, len(parts))
	var wg sync.WaitGroup
	for name, p := range parts {
		wg.Add(1)
		go func() { // ② everything starts at once
			defer wg.Done()
			v, err := p.Fetch(ctx)
			ch <- out{name, v, err}
		}()
	}
	wg.Wait()
	close(ch)
	res := Result{Data: map[string]any{}}
	for o := range ch {
		if o.err == nil {
			res.Data[o.name] = o.v
			continue
		}
		if parts[o.name].Required { // ③ an essential part is missing: fail
			return Result{}, fmt.Errorf("aggregate: %s: %w", o.name, o.err)
		}
		res.Missing = append(res.Missing, o.name) // ④ partial response
	}
	return res, nil
}
