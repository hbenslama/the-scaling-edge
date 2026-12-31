package retry

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// Budget limits retries to a share of the calls: at most
// Ratio retries per call, with an initial reserve.
type Budget struct {
	mu     sync.Mutex
	tokens float64
	Ratio  float64
	Max    float64
}

func NewBudget(ratio, max float64) *Budget {
	return &Budget{tokens: max, Ratio: ratio, Max: max}
}

// Call credits the budget on every normal call.
func (b *Budget) Call() {
	b.mu.Lock()
	b.tokens = min(b.Max, b.tokens+b.Ratio) // ⑥ 10%: 1 token / 10 calls
	b.mu.Unlock()
}

// Allow consumes one token per retry.
func (b *Budget) Allow() bool {
	if b == nil {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tokens < 1 {
		return false // ⑦ wide outage: stop retrying
	}
	b.tokens--
	return true
}

// SleepCtx waits for d, or returns if ctx is canceled.
func SleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Transient marks the errors a retry can fix.
var Transient = errors.New("transient error")

func IsTransient(err error) bool { return errors.Is(err, Transient) }

// Default: 4 attempts, 100 ms base, 2 s cap.
func Default(b *Budget) Policy {
	return Policy{
		Attempts: 4, Base: 100 * time.Millisecond, Cap: 2 * time.Second,
		Retryable: IsTransient, Budget: b,
		Rand: rand.Float64, Sleep: SleepCtx,
	}
}
