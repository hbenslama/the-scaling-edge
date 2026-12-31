// Package gateway implements the P121 LLM Gateway pattern from the book
// The Scaling Edge: a single entry point to the model providers, which
// holds the keys, applies quotas per team, logs, and switches to another
// provider on failure.
// Tested companion code: go test -race ./...
package gateway

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Provider: a model provider, behind a common interface.
type Provider interface {
	Name() string
	Complete(ctx context.Context, prompt string) (string, int, error)
}

// ErrQuota: the team has used up its token budget.
var ErrQuota = errors.New("token quota reached")

// Gateway: keys and quotas live here, not in the teams.
type Gateway struct {
	Providers []Provider     // in order of preference
	Quota     map[string]int // tokens per team and per period
	Log       func(string)
	mu        sync.Mutex
	used      map[string]int
}

// Complete serves a request on behalf of a team.
func (g *Gateway) Complete(ctx context.Context, team, prompt string) (
	string, error) {
	g.mu.Lock()
	if g.used == nil {
		g.used = map[string]int{}
	}
	if g.used[team] >= g.Quota[team] { // ① per-team quota
		g.mu.Unlock()
		g.Log(fmt.Sprintf("team=%s refused=quota", team))
		return "", ErrQuota
	}
	g.mu.Unlock()
	var last error
	for _, p := range g.Providers { // ② fallback in order
		out, tokens, err := p.Complete(ctx, prompt)
		if err != nil {
			g.Log(fmt.Sprintf("team=%s provider=%s error=%v",
				team, p.Name(), err))
			last = err
			continue
		}
		g.mu.Lock()
		g.used[team] += tokens // ③ consumption is counted here
		g.mu.Unlock()
		g.Log(fmt.Sprintf("team=%s provider=%s tokens=%d",
			team, p.Name(), tokens))
		return out, nil
	}
	return "", fmt.Errorf("all providers failed: %w", last)
}
