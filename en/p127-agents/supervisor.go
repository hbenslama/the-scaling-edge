// Package agents implements the P127 Agent Orchestration pattern from the
// book The Scaling Edge: a supervisor splits the task, hands each step to
// a specialized agent with its tools, and bounds the whole.
// Tested companion code: go test -race ./...
package agents

import (
	"errors"
	"fmt"
)

// Step: one step of the plan, handed to an agent.
type Step struct {
	Agent, Task  string
	Irreversible bool // sending, payment, deletion
}

// Agent: a specialist, with its own tools and prompt.
type Agent func(task string, state map[string]string) (string, error)

// ErrApproval: the step waits for a human approval (P128).
var ErrApproval = errors.New("human approval required")

// Supervisor runs a plan within a step budget.
type Supervisor struct {
	Agents   map[string]Agent
	MaxSteps int
	Log      func(string)
}

// Run returns the shared state, and the step where it stopped.
func (s Supervisor) Run(plan []Step) (map[string]string, int, error) {
	state := map[string]string{}
	for i, st := range plan {
		if i >= s.MaxSteps { // ① budget: no endless loop
			return state, i, fmt.Errorf("budget of %d steps reached",
				s.MaxSteps)
		}
		if st.Irreversible { // ② stop before, not after
			s.Log(fmt.Sprintf("%d. %s: awaiting approval", i+1,
				st.Task))
			return state, i, ErrApproval
		}
		ag, ok := s.Agents[st.Agent]
		if !ok {
			return state, i, fmt.Errorf("unknown agent: %s", st.Agent)
		}
		out, err := ag(st.Task, state)
		if err != nil { // ③ one retry, then report the error
			if out, err = ag(st.Task, state); err != nil {
				return state, i, fmt.Errorf("%s: %w", st.Agent, err)
			}
		}
		state[st.Agent] = out // ④ the result serves the next ones
		s.Log(fmt.Sprintf("%d. %s (%s): %s", i+1, st.Task, st.Agent, out))
	}
	return state, len(plan), nil
}
