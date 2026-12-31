// Package human implements the P128 Human in the Loop pattern from the
// book The Scaling Edge: a risky action proposed by an agent is only
// executed after approval by an authorized person, different from the
// requester, before a deadline.
// Tested companion code: go test -race ./...
package human

import (
	"errors"
	"fmt"
	"time"
)

// Action: what the agent proposes to do.
type Action struct {
	ID, By, What string
	Risk         int // 0 read, 1 reversible, 2 irreversible
	Expires      time.Time
	ApprovedBy   string
	Done         bool
}

// Queue: the pending actions, and their trail.
type Queue struct {
	Approvers map[string]bool
	Run       func(Action) error
	Log       func(string)
	items     map[string]*Action
}

// Propose records the action; low risk goes out right away.
func (q *Queue) Propose(a Action) error {
	if q.items == nil {
		q.items = map[string]*Action{}
	}
	q.items[a.ID] = &a
	if a.Risk < 2 { // ① only the irreversible waits
		return q.exec(&a, "without approval")
	}
	q.Log(fmt.Sprintf("%s: waiting, \"%s\"", a.ID, a.What))
	return nil
}

// Approve approves an action; execution follows, only once.
func (q *Queue) Approve(id, who string, now time.Time) error {
	a, ok := q.items[id]
	switch {
	case !ok:
		return errors.New("unknown action")
	case !q.Approvers[who]: // ② authorization
		return fmt.Errorf("%s is not authorized", who)
	case who == a.By: // ③ four eyes: no self-approval
		return errors.New("the requester cannot approve")
	case now.After(a.Expires): // ④ a late approval is worthless
		return errors.New("action expired, propose again")
	case a.Done:
		return errors.New("already executed")
	}
	a.ApprovedBy = who
	return q.exec(a, "approved by "+who)
}

func (q *Queue) exec(a *Action, how string) error {
	if err := q.Run(*a); err != nil {
		return err
	}
	a.Done = true // ⑤ trail: who, what, approved by whom
	q.Log(fmt.Sprintf("%s: executed, %s", a.ID, how))
	return nil
}
