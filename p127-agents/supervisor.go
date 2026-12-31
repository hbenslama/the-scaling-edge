// Package agents implémente le pattern P127 Orchestration d'agents du
// livre The Scaling Edge : un superviseur découpe la tâche, confie
// chaque étape à un agent spécialisé avec ses outils, et borne le tout.
// Code compagnon testé : go test -race ./...
package agents

import (
	"errors"
	"fmt"
)

// Step : une étape du plan, confiée à un agent.
type Step struct {
	Agent, Task  string
	Irreversible bool // envoi, paiement, suppression
}

// Agent : un spécialiste, avec ses propres outils et son prompt.
type Agent func(task string, state map[string]string) (string, error)

// ErrApproval : l'étape attend une validation humaine (P128).
var ErrApproval = errors.New("validation humaine requise")

// Supervisor exécute un plan dans un budget d'étapes.
type Supervisor struct {
	Agents   map[string]Agent
	MaxSteps int
	Log      func(string)
}

// Run renvoie l'état partagé, et l'étape où il s'est arrêté.
func (s Supervisor) Run(plan []Step) (map[string]string, int, error) {
	state := map[string]string{}
	for i, st := range plan {
		if i >= s.MaxSteps { // ① budget : pas de boucle sans fin
			return state, i, fmt.Errorf("budget de %d étapes atteint",
				s.MaxSteps)
		}
		if st.Irreversible { // ② on s'arrête avant, pas après
			s.Log(fmt.Sprintf("%d. %s : en attente de validation", i+1,
				st.Task))
			return state, i, ErrApproval
		}
		ag, ok := s.Agents[st.Agent]
		if !ok {
			return state, i, fmt.Errorf("agent inconnu : %s", st.Agent)
		}
		out, err := ag(st.Task, state)
		if err != nil { // ③ un nouvel essai, puis on remonte l'erreur
			if out, err = ag(st.Task, state); err != nil {
				return state, i, fmt.Errorf("%s : %w", st.Agent, err)
			}
		}
		state[st.Agent] = out // ④ le résultat sert aux suivants
		s.Log(fmt.Sprintf("%d. %s (%s) : %s", i+1, st.Task, st.Agent, out))
	}
	return state, len(plan), nil
}
