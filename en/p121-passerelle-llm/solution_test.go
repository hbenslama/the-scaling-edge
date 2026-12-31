package gateway

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// Solution to the exercise of entry P121. Statement and explanation:
// solutions/, at the root of the repository.

// Protected adds a per-call timeout and a circuit breaker to a provider.
type Protected struct {
	Provider
	Timeout time.Duration
	Now     func() time.Time
	mu      sync.Mutex
	fails   int
	until   time.Time
}

var ErrCircuit = errors.New("circuit open")

func (p *Protected) Complete(ctx context.Context, prompt string) (string, int, error) {
	p.mu.Lock()
	open := p.Now().Before(p.until)
	p.mu.Unlock()
	if open {
		return "", 0, ErrCircuit // the gateway tries the next provider right away
	}
	cctx, cancel := context.WithTimeout(ctx, p.Timeout)
	defer cancel()
	out, n, err := p.Provider.Complete(cctx, prompt)
	p.mu.Lock()
	defer p.mu.Unlock()
	switch {
	case err == nil:
		p.fails = 0
	case ctx.Err() == nil: // cancellation by the caller is not an outage
		if p.fails++; p.fails >= 3 {
			p.until, p.fails = p.Now().Add(30*time.Second), 2 // a single failed trial will reopen
		}
	}
	return out, n, err
}

type model struct {
	name  string
	hang  bool
	calls int
}

func (m *model) Name() string { return m.name }
func (m *model) Complete(ctx context.Context, _ string) (string, int, error) {
	m.calls++
	if m.hang {
		<-ctx.Done()
		return "", 0, ctx.Err()
	}
	return "ok", 10, nil
}

func TestHangingProviderIsCutOff(t *testing.T) {
	now := time.Unix(0, 0)
	slow, backup := &model{name: "a", hang: true}, &model{name: "b"}
	g := &Gateway{Quota: map[string]int{"support": 1000}, Log: func(string) {}, Providers: []Provider{
		&Protected{Provider: slow, Timeout: 5 * time.Millisecond, Now: func() time.Time { return now }}, backup}}
	for range 10 {
		if out, err := g.Complete(context.Background(), "support", "?"); err != nil || out != "ok" {
			t.Fatal(out, err)
		}
	}
	if slow.calls != 3 || backup.calls != 10 {
		t.Fatalf("%d %d", slow.calls, backup.calls)
	}
	now = now.Add(31 * time.Second)
	slow.hang = false
	g.Complete(context.Background(), "support", "?")
	if slow.calls != 4 || backup.calls != 10 {
		t.Fatalf("recovery: %d %d", slow.calls, backup.calls)
	}
}
