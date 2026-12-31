// Package humain implémente le pattern P128 Humain dans la boucle du
// livre The Scaling Edge : une action à risque proposée par un agent
// n'est exécutée qu'après la validation d'une personne habilitée,
// distincte du demandeur, avant une échéance.
// Code compagnon testé : go test -race ./...
package humain

import (
	"errors"
	"fmt"
	"time"
)

// Action : ce que l'agent propose de faire.
type Action struct {
	ID, By, What string
	Risk         int // 0 lecture, 1 réversible, 2 irréversible
	Expires      time.Time
	ApprovedBy   string
	Done         bool
}

// Queue : les actions en attente, et leur trace.
type Queue struct {
	Approvers map[string]bool
	Run       func(Action) error
	Log       func(string)
	items     map[string]*Action
}

// Propose enregistre l'action ; le faible risque part tout de suite.
func (q *Queue) Propose(a Action) error {
	if q.items == nil {
		q.items = map[string]*Action{}
	}
	q.items[a.ID] = &a
	if a.Risk < 2 { // ① seul l'irréversible attend
		return q.exec(&a, "sans validation")
	}
	q.Log(fmt.Sprintf("%s : en attente, « %s »", a.ID, a.What))
	return nil
}

// Approve valide une action ; l'exécution suit, une seule fois.
func (q *Queue) Approve(id, who string, now time.Time) error {
	a, ok := q.items[id]
	switch {
	case !ok:
		return errors.New("action inconnue")
	case !q.Approvers[who]: // ② habilitation
		return fmt.Errorf("%s n'est pas habilité", who)
	case who == a.By: // ③ quatre yeux : pas d'auto-validation
		return errors.New("le demandeur ne peut pas valider")
	case now.After(a.Expires): // ④ une validation tardive ne vaut rien
		return errors.New("action expirée, à reproposer")
	case a.Done:
		return errors.New("déjà exécutée")
	}
	a.ApprovedBy = who
	return q.exec(a, "validée par "+who)
}

func (q *Queue) exec(a *Action, how string) error {
	if err := q.Run(*a); err != nil {
		return err
	}
	a.Done = true // ⑤ trace : qui, quoi, validé par qui
	q.Log(fmt.Sprintf("%s : exécutée, %s", a.ID, how))
	return nil
}
