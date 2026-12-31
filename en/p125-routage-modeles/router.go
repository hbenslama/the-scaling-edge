// Package routing implements the P125 Model Routing and Fallback pattern
// from the book The Scaling Edge: each task goes to the cheapest model
// that can do it, with a fallback chain when it is missing.
// Tested companion code: go test -race ./...
package routing

import (
	"context"
	"fmt"
)

// Model: a model, its price and its call.
type Model struct {
	Name         string
	EurosPerMTok float64 // price per million tokens
	Call         func(ctx context.Context, prompt string) (string, int, error)
}

// Route: a kind of task and its chain of models, from the preferred one to
// the last resort.
type Route struct {
	Kind  string
	Chain []Model
}

// Router picks the chain according to the kind of task.
type Router struct {
	Routes  map[string]Route
	Default Route
}

// Do runs the task and returns the model used and the cost.
func (r Router) Do(ctx context.Context, kind, prompt string) (
	out, used string, cost float64, err error) {
	route, ok := r.Routes[kind] // ① the task picks the chain
	if !ok {
		route = r.Default
	}
	var last error
	for _, m := range route.Chain {
		if err := ctx.Err(); err != nil {
			return "", "", 0, err
		}
		res, tok, err := m.Call(ctx, prompt)
		if err != nil { // ② fall back to the next
			last = fmt.Errorf("%s: %w", m.Name, err)
			continue
		}
		cost := float64(tok) / 1e6 * m.EurosPerMTok // ③ actual cost
		return res, m.Name, cost, nil
	}
	return "", "", 0, fmt.Errorf("chain %s exhausted: %w",
		route.Kind, last)
}
