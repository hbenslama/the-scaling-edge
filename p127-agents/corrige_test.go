package agents

import (
	"errors"
	"testing"
)

// Corrigé de l'exercice de la fiche P127. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Costed enveloppe un agent : son prix est réservé avant l'appel.
type Purse struct{ MaxCents, spent int }

var ErrBudget = errors.New("budget en euros atteint")

func (p *Purse) Costed(estimateCents int, ag Agent) Agent {
	return func(task string, state map[string]string) (string, error) {
		if p.spent+estimateCents > p.MaxCents {
			return "", ErrBudget // avant de payer, pas après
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
