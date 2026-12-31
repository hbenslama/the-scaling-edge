package agents

import (
	"errors"
	"testing"
)

// Solution to the exercise of entry P127. Statement and explanation:
// solutions/, at the root of the repository.

// Costed wraps an agent: its price is reserved before the call.
type Purse struct{ MaxCents, spent int }

var ErrBudget = errors.New("euro budget reached")

func (p *Purse) Costed(estimateCents int, ag Agent) Agent {
	return func(task string, state map[string]string) (string, error) {
		if p.spent+estimateCents > p.MaxCents {
			return "", ErrBudget // before paying, not after
		}
		p.spent += estimateCents
		return ag(task, state)
	}
}

func TestBudgetStopsThePlan(t *testing.T) {
	p := &Purse{MaxCents: 50}
	calls := 0
	writer := p.Costed(20, func(string, map[string]string) (string, error) { calls++; return "ok", nil })
	s := Supervisor{Agents: map[string]Agent{"writer": writer}, MaxSteps: 10, Log: func(string) {}}
	plan := []Step{{Agent: "writer", Task: "1"}, {Agent: "writer", Task: "2"}, {Agent: "writer", Task: "3"}}
	_, done, err := s.Run(plan)
	if !errors.Is(err, ErrBudget) || done != 2 || calls != 2 || p.spent != 40 {
		t.Fatalf("%v, %d, %d, %d", err, done, calls, p.spent)
	}
}
