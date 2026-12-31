package retry

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// Budget limite les nouveaux essais à une part des appels : au plus
// Ratio nouveaux essais par appel, avec une réserve initiale.
type Budget struct {
	mu     sync.Mutex
	tokens float64
	Ratio  float64
	Max    float64
}

func NewBudget(ratio, max float64) *Budget {
	return &Budget{tokens: max, Ratio: ratio, Max: max}
}

// Call crédite le budget à chaque appel normal.
func (b *Budget) Call() {
	b.mu.Lock()
	b.tokens = min(b.Max, b.tokens+b.Ratio) // ⑥ 10 % : 1 jeton / 10 appels
	b.mu.Unlock()
}

// Allow consomme un jeton par nouvel essai.
func (b *Budget) Allow() bool {
	if b == nil {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tokens < 1 {
		return false // ⑦ panne large : on cesse de réessayer
	}
	b.tokens--
	return true
}

// SleepCtx attend d, ou rend la main si ctx est annulé.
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

// Transient marque les erreurs qu'un nouvel essai peut corriger.
var Transient = errors.New("erreur passagère")

func IsTransient(err error) bool { return errors.Is(err, Transient) }

// Default : 4 essais, 100 ms de base, 2 s de plafond.
func Default(b *Budget) Policy {
	return Policy{
		Attempts: 4, Base: 100 * time.Millisecond, Cap: 2 * time.Second,
		Retryable: IsTransient, Budget: b,
		Rand: rand.Float64, Sleep: SleepCtx,
	}
}
